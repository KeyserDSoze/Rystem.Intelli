package infrastructures

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// RuntimeTag is the pinned llama.cpp release. Archives and digests are fixed here;
// the digests are the SHA-256 values GitHub reports for the upstream release assets.
const RuntimeTag = "b13335"

const runtimeBase = "https://github.com/ggml-org/llama.cpp/releases/download/" + RuntimeTag + "/"
const maxRuntimeArchive = 64 << 20
const maxRuntimeExpanded = 400 << 20
const maxRuntimeFiles = 2000

type RuntimeAsset struct {
	Name   string
	SHA256 string
	Zip    bool
}

var runtimeAssets = map[string]RuntimeAsset{
	"windows/amd64": {"llama-b13335-bin-win-cpu-x64.zip", "aca0b3e0b4869932c8ff912c44b581c607361711c81a82dac134d93301b63c49", true},
	"windows/arm64": {"llama-b13335-bin-win-cpu-arm64.zip", "a38d5f738a0a05be7d322c6a908bbca154d547b359e37ae60a7338943d41ac67", true},
	"darwin/arm64":  {"llama-b13335-bin-macos-arm64.tar.gz", "b2b4a5f84587254a49bdfe3a42ccd4678a15c87484d864e44a6f43f44defe2e6", false},
	"linux/amd64":   {"llama-b13335-bin-ubuntu-x64.tar.gz", "68014731fa55d175a907b4ece891da0523ac4cc6e323e90bd3d442076c5d2a1c", false},
	"linux/arm64":   {"llama-b13335-bin-ubuntu-arm64.tar.gz", "c882dce6b98380fbcb271d067f107c28abcdd62ba8db6b2e9b119cf12a2b90c5", false},
}

// RuntimeAssetFor reports the pinned archive for a platform, if upstream publishes one.
func RuntimeAssetFor(goos, goarch string) (RuntimeAsset, bool) {
	a, ok := runtimeAssets[goos+"/"+goarch]
	return a, ok
}

func serverName() string {
	if runtime.GOOS == "windows" {
		return "llama-server.exe"
	}
	return "llama-server"
}

// RuntimeRoot is the private per-user directory for installed runtimes.
func RuntimeRoot() (string, error) {
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			h, e := os.UserHomeDir()
			if e != nil {
				return "", e
			}
			base = filepath.Join(h, "AppData", "Local")
		}
		return filepath.Join(base, "Intelli", "runtime"), nil
	case "darwin":
		h, e := os.UserHomeDir()
		if e != nil {
			return "", e
		}
		return filepath.Join(h, "Library", "Application Support", "Intelli", "runtime"), nil
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" && filepath.IsAbs(x) {
		return filepath.Join(x, "intelli", "runtime"), nil
	}
	h, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(h, ".local", "share", "intelli", "runtime"), nil
}

// findServerIn locates llama-server inside an installed runtime directory.
func findServerIn(dir string) string {
	found := ""
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			if rel, e := filepath.Rel(dir, path); e == nil && strings.Count(rel, string(filepath.Separator)) >= 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == serverName() && d.Type().IsRegular() {
			found = path
		}
		return nil
	})
	return found
}

// FindServer returns llama-server from PATH, or from the runtime Intelli installed.
func FindServer() (string, error) {
	if p, e := exec.LookPath("llama-server"); e == nil {
		return p, nil
	}
	root, e := RuntimeRoot()
	if e == nil {
		if p := findServerIn(filepath.Join(root, "llama-"+RuntimeTag)); p != "" {
			return p, nil
		}
	}
	return "", fmt.Errorf("llama-server not found; run setup to install the pinned runtime, or install llama.cpp and add it to PATH")
}

func safeJoin(dest, name string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(name))
	if clean == "." || filepath.IsAbs(clean) || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || clean == ".." || filepath.VolumeName(clean) != "" {
		return "", fmt.Errorf("unsafe archive path %q", name)
	}
	return filepath.Join(dest, clean), nil
}

func writeEntry(path string, r io.Reader, mode os.FileMode, budget *int64) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	n, e := io.Copy(f, io.LimitReader(r, *budget+1))
	if ce := f.Close(); e == nil {
		e = ce
	}
	*budget -= n
	if e != nil {
		return e
	}
	if *budget < 0 {
		return fmt.Errorf("runtime archive expands beyond the limit")
	}
	return nil
}

func extractRuntimeZip(data []byte, dest string) error {
	zr, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return e
	}
	if len(zr.File) > maxRuntimeFiles {
		return fmt.Errorf("runtime archive has too many entries")
	}
	budget := int64(maxRuntimeExpanded)
	for _, f := range zr.File {
		path, e := safeJoin(dest, f.Name)
		if e != nil {
			return e
		}
		switch {
		case f.FileInfo().IsDir():
			if e = os.MkdirAll(path, 0700); e != nil {
				return e
			}
		case f.Mode().IsRegular():
			rc, e := f.Open()
			if e != nil {
				return e
			}
			e = writeEntry(path, rc, 0700, &budget)
			rc.Close()
			if e != nil {
				return e
			}
		default:
			return fmt.Errorf("unsupported entry type in %q", f.Name)
		}
	}
	return nil
}

func extractRuntimeTar(data []byte, dest string) error {
	gz, e := gzip.NewReader(bytes.NewReader(data))
	if e != nil {
		return e
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	budget := int64(maxRuntimeExpanded)
	files := 0
	links := map[string]string{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if files++; files > maxRuntimeFiles {
			return fmt.Errorf("runtime archive has too many entries")
		}
		path, e := safeJoin(dest, h.Name)
		if e != nil {
			return e
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if e = os.MkdirAll(path, 0700); e != nil {
				return e
			}
		case tar.TypeReg:
			mode := os.FileMode(0600)
			if h.FileInfo().Mode().Perm()&0100 != 0 {
				mode = 0700
			}
			if e = writeEntry(path, tr, mode, &budget); e != nil {
				return e
			}
		case tar.TypeSymlink:
			// Only relative links that stay inside the runtime are accepted; created after the files.
			target := filepath.Clean(filepath.Join(filepath.Dir(path), filepath.FromSlash(h.Linkname)))
			if filepath.IsAbs(h.Linkname) || !strings.HasPrefix(target, filepath.Clean(dest)+string(filepath.Separator)) {
				return fmt.Errorf("symbolic link %q leaves the runtime", h.Name)
			}
			links[path] = h.Linkname
		default:
			return fmt.Errorf("unsupported entry type in %q", h.Name)
		}
	}
	for path, target := range links {
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return e
		}
		if e := os.Symlink(target, path); e != nil {
			return e
		}
	}
	return nil
}

// RuntimeInstaller downloads and activates a pinned runtime. Fields exist for tests.
type RuntimeInstaller struct {
	Client *http.Client
	Base   string
	Asset  RuntimeAsset
	Root   string
	Tag    string
	Out    io.Writer
}

func NewRuntimeInstaller(out io.Writer) (*RuntimeInstaller, error) {
	asset, ok := RuntimeAssetFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return nil, fmt.Errorf("no prebuilt llama.cpp %s runtime is published for %s/%s; install llama.cpp with your package manager (for example brew install llama.cpp) and make sure llama-server is on PATH", RuntimeTag, runtime.GOOS, runtime.GOARCH)
	}
	root, e := RuntimeRoot()
	if e != nil {
		return nil, e
	}
	allowed := map[string]bool{"github.com": true, "release-assets.githubusercontent.com": true, "objects.githubusercontent.com": true, "github-releases.githubusercontent.com": true}
	client := &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 || r.URL.Scheme != "https" || !allowed[r.URL.Host] || r.URL.User != nil {
			return fmt.Errorf("untrusted runtime redirect")
		}
		return nil
	}}
	return &RuntimeInstaller{Client: client, Base: runtimeBase, Asset: asset, Root: root, Tag: RuntimeTag, Out: out}, nil
}

func (r *RuntimeInstaller) say(format string, a ...any) {
	if r.Out != nil {
		fmt.Fprintf(r.Out, format+"\n", a...)
	}
}

// Install returns the llama-server path. An existing installation is never overwritten.
func (r *RuntimeInstaller) Install(ctx context.Context) (string, error) {
	if IsPrivileged() {
		return "", fmt.Errorf("refusing to install as root or Administrator")
	}
	final := filepath.Join(r.Root, "llama-"+r.Tag)
	if p := findServerIn(final); p != "" {
		return p, nil
	}
	if _, e := os.Lstat(final); e == nil {
		return "", fmt.Errorf("%s exists but contains no llama-server; remove it and retry", final)
	}
	if e := os.MkdirAll(r.Root, 0700); e != nil {
		return "", e
	}
	r.say("Downloading %s ...", r.Asset.Name)
	req, e := http.NewRequestWithContext(ctx, "GET", r.Base+r.Asset.Name, nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("User-Agent", "Rystem.Intelli runtime installer")
	resp, e := r.Client.Do(req)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("runtime download HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxRuntimeArchive {
		return "", fmt.Errorf("runtime archive is larger than the %d MiB limit", maxRuntimeArchive>>20)
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, maxRuntimeArchive+1))
	if e != nil {
		return "", e
	}
	if len(data) > maxRuntimeArchive {
		return "", fmt.Errorf("runtime archive is larger than the %d MiB limit", maxRuntimeArchive>>20)
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != r.Asset.SHA256 {
		return "", fmt.Errorf("runtime SHA-256 mismatch; nothing was installed")
	}
	r.say("SHA-256 verified. Extracting ...")
	stage, e := os.MkdirTemp(r.Root, ".stage-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(stage)
	if r.Asset.Zip {
		e = extractRuntimeZip(data, stage)
	} else {
		e = extractRuntimeTar(data, stage)
	}
	if e != nil {
		return "", e
	}
	staged := findServerIn(stage)
	if staged == "" {
		return "", fmt.Errorf("the archive contains no %s", serverName())
	}
	vctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(vctx, staged, "--version")
	cmd.Env = scriptEnvironment()
	if out, e := cmd.CombinedOutput(); e != nil {
		return "", fmt.Errorf("the downloaded runtime does not start on this system (%v): %s", e, clean(string(out), 200))
	}
	if e = os.Rename(stage, final); e != nil {
		return "", e
	}
	p := findServerIn(final)
	r.say("Installed %s", p)
	return p, nil
}
