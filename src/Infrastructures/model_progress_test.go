package infrastructures

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDownloadingBytesCountsPartialFilesOnly(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "models--x", "blobs")
	if e := os.MkdirAll(dir, 0o700); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(dir, "abc.downloadInProgress"), make([]byte, 5000), 0o600)
	os.WriteFile(filepath.Join(dir, "done.gguf"), make([]byte, 9000), 0o600)
	if n, ok := downloadingBytes(root, filepath.Join(root, "missing")); !ok || n != 5000 {
		t.Fatalf("%d %v", n, ok)
	}
	if _, ok := downloadingBytes(t.TempDir()); ok {
		t.Fatal("an empty cache is not a download")
	}
}

func TestStartStatusReportsPhases(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("LLAMA_CACHE", cache)
	var out bytes.Buffer
	StatusOut = &out
	defer func() { StatusOut = nil }()
	s := newStartStatus("coder7")
	start := time.Now()
	s.tick(start)
	os.MkdirAll(filepath.Join(cache, "blobs"), 0o700)
	part := filepath.Join(cache, "blobs", "m.downloadInProgress")
	os.WriteFile(part, make([]byte, 1_000_000), 0o600)
	s.tick(start.Add(2 * time.Second))
	os.WriteFile(part, make([]byte, 3_000_000), 0o600)
	if !s.tick(start.Add(6 * time.Second)) {
		t.Fatal("growth must count as progress")
	}
	os.Remove(part)
	s.tick(start.Add(40 * time.Second))
	got := out.String()
	for _, want := range []string{"Starting the local AI runtime", "Downloading the model", "of about 4.7 GB", "Loading the model into memory"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestModelReadyMarker(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if ModelReady("lite") {
		t.Fatal("not ready before a successful start")
	}
	MarkModelReady("lite")
	if !ModelReady("lite") || ModelReady("coder3") {
		t.Fatal("marker must be per model")
	}
}

func TestCacheRootsIncludesHuggingFaceHub(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "xdg"))
	t.Setenv("LLAMA_CACHE", "")
	t.Setenv("HF_HOME", "")
	t.Setenv("HF_HUB_CACHE", "")
	joined := strings.Join(cacheRoots(), "\n")
	for _, want := range []string{filepath.Join(home, "xdg", "huggingface", "hub"), filepath.Join(home, ".cache", "huggingface", "hub")} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %s in\n%s", want, joined)
		}
	}
}
