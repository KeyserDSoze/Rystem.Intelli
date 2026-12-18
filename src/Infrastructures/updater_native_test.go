package infrastructures

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// buildFor compiles a real program for a target, so the validator sees genuine ELF, Mach-O and PE files.
func buildFor(t *testing.T, goos, goarch string) []byte {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "main.go")
	os.WriteFile(src, []byte("package main\nfunc main(){}\n"), 0600)
	out := filepath.Join(dir, "out")
	cmd := exec.Command("go", "build", "-o", out, src)
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0", "GO111MODULE=off", "GOFLAGS=")
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("cannot cross-compile %s/%s: %v %s", goos, goarch, err, b)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func tmpFile(t *testing.T, data []byte) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "bin-*")
	if err != nil {
		t.Fatal(err)
	}
	f.Write(data)
	f.Seek(0, 0)
	t.Cleanup(func() { f.Close() })
	return f
}

func TestValidateBinaryEveryPlatform(t *testing.T) {
	targets := [][2]string{{"linux", "amd64"}, {"linux", "arm64"}, {"darwin", "amd64"}, {"darwin", "arm64"}, {"windows", "amd64"}, {"windows", "arm64"}}
	bins := map[[2]string][]byte{}
	for _, tg := range targets {
		bins[tg] = buildFor(t, tg[0], tg[1])
	}
	for _, want := range targets {
		for _, have := range targets {
			err := validateBinary(tmpFile(t, bins[have]), want[0], want[1])
			if want == have && err != nil {
				t.Errorf("%v rejected its own format: %v", want, err)
			}
			if want != have && err == nil {
				t.Errorf("a %v binary was accepted as %v", have, want)
			}
		}
	}
	if validateBinary(tmpFile(t, []byte("#!/bin/sh\necho hi\n")), "linux", "amd64") == nil {
		t.Error("a script must not pass as an executable")
	}
}

func TestStageExecutableFromTarAndZip(t *testing.T) {
	linux := buildFor(t, "linux", "amd64")
	win := buildFor(t, "windows", "amd64")
	var tgz bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "intelli", Typeflag: tar.TypeReg, Mode: 0755, Size: int64(len(linux))})
	tw.Write(linux)
	tw.Close()
	gz.Close()
	if err := stageExecutable(tgz.Bytes(), tmpFile(t, nil), "linux", "amd64"); err != nil {
		t.Fatal(err)
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("intelli.exe")
	w.Write(win)
	w2, _ := zw.Create("rystem.exe")
	w2.Write(win)
	zw.Close()
	if err := stageExecutable(zb.Bytes(), tmpFile(t, nil), "windows", "amd64"); err != nil {
		t.Fatal(err)
	}
	if err := stageExecutable(zb.Bytes(), tmpFile(t, nil), "windows", "arm64"); err == nil {
		t.Error("an amd64 PE accepted for arm64")
	}
	if err := stageExecutable(zb.Bytes(), tmpFile(t, nil), "linux", "amd64"); err == nil {
		t.Error("a zip accepted for Linux (no intelli entry)")
	}
}

func TestNativeAssetNames(t *testing.T) {
	cases := map[[2]string]string{
		{"linux", "amd64"}:   "intelli-0.0.9-linux-amd64.tar.gz",
		{"darwin", "arm64"}:  "intelli-0.0.9-darwin-arm64.tar.gz",
		{"windows", "amd64"}: "intelli-0.0.9-windows-native-amd64.zip",
		{"windows", "arm64"}: "intelli-0.0.9-windows-native-arm64.zip",
	}
	for k, want := range cases {
		if got, err := nativeAsset("0.0.9", k[0], k[1]); err != nil || got != want {
			t.Errorf("%v: %q %v", k, got, err)
		}
	}
	for _, bad := range [][2]string{{"freebsd", "amd64"}, {"linux", "386"}} {
		if _, err := nativeAsset("0.0.9", bad[0], bad[1]); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
