//go:build windows

package infrastructures

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func currentArch() string { return runtime.GOARCH }

// The running test binary is a genuine PE executable for this CPU: use it as the update payload.
func thisPE(t *testing.T) []byte {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHelperSleepUntilKilled(t *testing.T) {
	if os.Getenv("INTELLI_HELPER_SLEEP") == "" {
		t.Skip("helper process")
	}
	time.Sleep(time.Minute)
}

func TestInstallAtomicWindows(t *testing.T) {
	payload := thisPE(t)
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("intelli.exe")
	w.Write(payload)
	zw.Close()
	sum := sha256.Sum256(zb.Bytes())
	asset := "intelli-0.0.3-windows-native-" + currentArch() + ".zip"
	dir := t.TempDir()
	target := filepath.Join(dir, "intelli.exe")
	if err := os.WriteFile(target, []byte("old executable"), 0755); err != nil {
		t.Fatal(err)
	}
	u := &Updater{goos: "windows", arch: currentArch(), client: &http.Client{Transport: updateTransport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case releaseDownload + "v0.0.3/SHA256SUMS":
			return response(200, []byte(fmt.Sprintf("%x  %s\n", sum, asset))), nil
		case releaseDownload + "v0.0.3/" + asset:
			return response(200, zb.Bytes()), nil
		}
		t.Fatal(r.URL)
		return nil, nil
	})}}
	if err := u.Install(context.Background(), Release{Version: "0.0.3", assets: map[string]bool{asset: true, "SHA256SUMS": true}}, target); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); !bytes.Equal(got, payload) {
		t.Fatal("the executable was not replaced")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".intelli-update-*")); len(left) != 0 {
		t.Fatalf("staging files leaked: %v", left)
	}
}

// Windows cannot overwrite a running image but can rename it: the swap must work while the program runs.
func TestReplaceRunningExecutable(t *testing.T) {
	dir := t.TempDir()
	running := filepath.Join(dir, "running.exe")
	if err := os.WriteFile(running, thisPE(t), 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(running, "-test.run=^TestHelperSleepUntilKilled$")
	cmd.Env = append(os.Environ(), "INTELLI_HELPER_SLEEP=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	time.Sleep(500 * time.Millisecond)
	staged := filepath.Join(dir, "staged.exe")
	if err := os.WriteFile(staged, []byte("new version"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := replaceExecutable(staged, running); err != nil {
		t.Fatalf("a running executable must be replaceable: %v", err)
	}
	if got, _ := os.ReadFile(running); string(got) != "new version" {
		t.Fatal("new content missing")
	}
	f, _ := os.Open(running)
	io.Copy(io.Discard, f)
	f.Close()
}

func TestAliasCopyRefreshesIntelliCopyAndKeepsForeignFile(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "intelli.exe")
	copyBytes := append([]byte("MZ"), intelliMarker...)
	if err := os.WriteFile(exe, copyBytes, 0755); err != nil {
		t.Fatal(err)
	}
	created, err := EnsureAlias(exe)
	alias := filepath.Join(dir, "rystem.exe")
	if err != nil || created != alias {
		t.Fatalf("%q %v", created, err)
	}
	if again, err := EnsureAlias(exe); err != nil || again != "" {
		t.Fatalf("an identical copy must be left alone: %q %v", again, err)
	}
	newer := append(copyBytes, []byte(" v2")...)
	os.WriteFile(exe, newer, 0755)
	if refreshed, err := EnsureAlias(exe); err != nil || refreshed != alias {
		t.Fatalf("a stale Intelli copy must be refreshed: %q %v", refreshed, err)
	}
	if got, _ := os.ReadFile(alias); !bytes.Equal(got, newer) {
		t.Fatal("alias content not refreshed")
	}
	os.WriteFile(alias, []byte("someone else's rystem"), 0755)
	if _, err := EnsureAlias(exe); err == nil {
		t.Fatal("an unrelated rystem.exe must never be replaced")
	}
	if got, _ := os.ReadFile(alias); string(got) != "someone else's rystem" {
		t.Fatal("foreign file was modified")
	}
}
