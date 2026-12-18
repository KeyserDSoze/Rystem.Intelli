//go:build !windows

package infrastructures

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type entry struct {
	name, body, link string
	mode             int64
	typ              byte
}

func tgz(t *testing.T, entries []entry) []byte {
	t.Helper()
	var raw bytes.Buffer
	gz := gzip.NewWriter(&raw)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		h := &tar.Header{Name: e.name, Typeflag: typ, Mode: e.mode, Linkname: e.link}
		if typ == tar.TypeReg {
			h.Size = int64(len(e.body))
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if typ == tar.TypeReg {
			tw.Write([]byte(e.body))
		}
	}
	tw.Close()
	gz.Close()
	return raw.Bytes()
}

func zipOf(t *testing.T, entries []entry) []byte {
	t.Helper()
	var raw bytes.Buffer
	zw := zip.NewWriter(&raw)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(e.body))
	}
	zw.Close()
	return raw.Bytes()
}

func installerFor(t *testing.T, archive []byte, zipped bool, digest string) (*RuntimeInstaller, string, *bytes.Buffer) {
	t.Helper()
	if IsPrivileged() {
		t.Skip("requires a non-privileged user")
	}
	if digest == "" {
		sum := sha256.Sum256(archive)
		digest = hex.EncodeToString(sum[:])
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/runtime.archive") {
			http.NotFound(w, r)
			return
		}
		w.Write(archive)
	}))
	t.Cleanup(srv.Close)
	root := filepath.Join(t.TempDir(), "runtime")
	out := &bytes.Buffer{}
	return &RuntimeInstaller{Client: srv.Client(), Base: srv.URL + "/", Asset: RuntimeAsset{Name: "runtime.archive", SHA256: digest, Zip: zipped}, Root: root, Tag: "btest", Out: out}, root, out
}

const fakeServer = "#!/bin/sh\necho 'version: test'\n"

func TestInstallRuntimeTarGz(t *testing.T) {
	archive := tgz(t, []entry{
		{name: "llama-btest/", typ: tar.TypeDir, mode: 0755},
		{name: "llama-btest/llama-server", body: fakeServer, mode: 0755},
		{name: "llama-btest/libggml.so.1", body: "lib", mode: 0644},
		{name: "llama-btest/libggml.so", typ: tar.TypeSymlink, link: "libggml.so.1"},
	})
	r, root, out := installerFor(t, archive, false, "")
	p, err := r.Install(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p) != "llama-server" || !strings.HasPrefix(p, filepath.Join(root, "llama-btest")) {
		t.Fatal(p)
	}
	if st, _ := os.Lstat(filepath.Join(root, "llama-btest", "llama-btest", "libggml.so")); st == nil || st.Mode()&os.ModeSymlink == 0 {
		t.Fatal("relative symlink inside the runtime must be preserved")
	}
	if !strings.Contains(out.String(), "SHA-256 verified") {
		t.Fatal(out.String())
	}
	if left, _ := filepath.Glob(filepath.Join(root, ".stage-*")); len(left) != 0 {
		t.Fatalf("staging left behind: %v", left)
	}
	// A second run finds the installation and downloads nothing.
	r.Base = "https://127.0.0.1:1/unreachable/"
	if p2, err := r.Install(context.Background()); err != nil || p2 != p {
		t.Fatalf("existing runtime must be reused: %v %s", err, p2)
	}
}

func TestInstallRuntimeZip(t *testing.T) {
	r, _, _ := installerFor(t, zipOf(t, []entry{{name: "llama-server", body: fakeServer}, {name: "ggml.dll", body: "x"}}), true, "")
	p, err := r.Install(context.Background())
	if err != nil || filepath.Base(p) != "llama-server" {
		t.Fatalf("%v %s", err, p)
	}
}

func TestInstallRuntimeRejectsDigestMismatch(t *testing.T) {
	archive := tgz(t, []entry{{name: "llama-server", body: fakeServer, mode: 0755}})
	r, root, _ := installerFor(t, archive, false, strings.Repeat("0", 64))
	if _, err := r.Install(context.Background()); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "llama-btest")); err == nil {
		t.Fatal("nothing may be activated after a digest mismatch")
	}
}

func TestInstallRuntimeRejectsUnsafeArchives(t *testing.T) {
	cases := map[string][]entry{
		"parent traversal": {{name: "../evil", body: "x", mode: 0644}},
		"deep traversal":   {{name: "a/../../evil", body: "x", mode: 0644}},
		"absolute path":    {{name: "/tmp/evil", body: "x", mode: 0644}},
		"link escape":      {{name: "llama-server", body: fakeServer, mode: 0755}, {name: "l", typ: tar.TypeSymlink, link: "../../etc/passwd"}},
		"absolute link":    {{name: "llama-server", body: fakeServer, mode: 0755}, {name: "l", typ: tar.TypeSymlink, link: "/etc/passwd"}},
		"device":           {{name: "llama-server", body: fakeServer, mode: 0755}, {name: "d", typ: tar.TypeChar}},
	}
	for name, entries := range cases {
		r, root, _ := installerFor(t, tgz(t, entries), false, "")
		if _, err := r.Install(context.Background()); err == nil {
			t.Errorf("%s: accepted", name)
		}
		if _, err := os.Stat(filepath.Join(root, "llama-btest")); err == nil {
			t.Errorf("%s: activated", name)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(root), "evil")); err == nil {
			t.Errorf("%s: wrote outside the runtime", name)
		}
	}
	r, _, _ := installerFor(t, zipOf(t, []entry{{name: "../evil", body: "x"}}), true, "")
	if _, err := r.Install(context.Background()); err == nil {
		t.Error("zip traversal accepted")
	}
}

func TestInstallRuntimeNeverActivatesABrokenBinary(t *testing.T) {
	archive := tgz(t, []entry{{name: "llama-server", body: "#!/bin/sh\nexit 3\n", mode: 0755}})
	r, root, _ := installerFor(t, archive, false, "")
	if _, err := r.Install(context.Background()); err == nil || !strings.Contains(err.Error(), "does not start") {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "llama-btest")); err == nil {
		t.Fatal("a runtime that fails --version must not be activated")
	}
}

func TestInstallRuntimeRefusesToOverwrite(t *testing.T) {
	archive := tgz(t, []entry{{name: "llama-server", body: fakeServer, mode: 0755}})
	r, root, _ := installerFor(t, archive, false, "")
	foreign := filepath.Join(root, "llama-btest")
	if err := os.MkdirAll(foreign, 0700); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(foreign, "keep.txt"), []byte("mine"), 0600)
	if _, err := r.Install(context.Background()); err == nil {
		t.Fatal("an existing directory without llama-server must not be replaced")
	}
	if b, _ := os.ReadFile(filepath.Join(foreign, "keep.txt")); string(b) != "mine" {
		t.Fatal("existing files were modified")
	}
}

func TestInstallRuntimeHTTPFailure(t *testing.T) {
	r, _, _ := installerFor(t, []byte("x"), false, "")
	r.Asset.Name = "missing.archive"
	if _, err := r.Install(context.Background()); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("%v", err)
	}
}

func TestPinnedRuntimeAssets(t *testing.T) {
	for _, key := range []string{"windows/amd64", "windows/arm64", "darwin/arm64", "linux/amd64", "linux/arm64"} {
		a, ok := runtimeAssets[key]
		if !ok || len(a.SHA256) != 64 || !strings.Contains(a.Name, RuntimeTag) {
			t.Errorf("%s: %+v", key, a)
		}
		if strings.HasSuffix(a.Name, ".zip") != a.Zip {
			t.Errorf("%s: archive kind does not match the name", key)
		}
	}
	if _, ok := RuntimeAssetFor("darwin", "amd64"); ok {
		t.Error("upstream publishes no Intel macOS archive; the installer must say so instead of guessing")
	}
}

func TestFindServerPrefersPathThenInstalledRuntime(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if _, err := FindServer(); err == nil {
		t.Fatal("expected not found")
	}
	root, _ := RuntimeRoot()
	dir := filepath.Join(root, "llama-"+RuntimeTag, "bin")
	os.MkdirAll(dir, 0700)
	os.WriteFile(filepath.Join(dir, serverName()), []byte(fakeServer), 0700)
	if p, err := FindServer(); err != nil || filepath.Base(p) != serverName() {
		t.Fatalf("%v %s", err, p)
	}
}
