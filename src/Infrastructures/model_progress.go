package infrastructures

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// StatusOut receives human-readable start-up progress (download and loading). Nil keeps it silent.
var StatusOut io.Writer

// ModelApproxBytes are rough download sizes, only used to show progress and warn before a first download.
var ModelApproxBytes = map[string]int64{
	"nl2sh":  1_100_000_000,
	"lite":   400_000_000,
	"coder3": 2_000_000_000,
	"coder7": 4_700_000_000,
}

// cacheRoots lists where llama.cpp may keep downloaded models: its own cache or the Hugging Face hub cache.
func cacheRoots() []string {
	var roots []string
	add := func(p string) {
		if p != "" {
			roots = append(roots, p)
		}
	}
	add(os.Getenv("LLAMA_CACHE"))
	add(os.Getenv("HF_HUB_CACHE"))
	if d := os.Getenv("HF_HOME"); d != "" {
		add(filepath.Join(d, "hub"))
	}
	home, _ := os.UserHomeDir()
	if d := os.Getenv("XDG_CACHE_HOME"); d != "" {
		add(filepath.Join(d, "huggingface", "hub"))
		add(filepath.Join(d, "llama.cpp"))
	}
	if home != "" {
		add(filepath.Join(home, ".cache", "huggingface", "hub"))
		add(filepath.Join(home, ".cache", "llama.cpp"))
		if runtime.GOOS == "darwin" {
			add(filepath.Join(home, "Library", "Caches", "llama.cpp"))
		}
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" && runtime.GOOS == "windows" {
		add(filepath.Join(d, "llama.cpp"))
		add(filepath.Join(d, "huggingface", "hub"))
	}
	return roots
}

// downloadingBytes sums the partial files of downloads in progress (bounded directory walk).
func downloadingBytes(roots ...string) (int64, bool) {
	var total int64
	found := false
	visited := 0
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		entries, e := os.ReadDir(dir)
		if e != nil || visited > 2000 {
			return
		}
		for _, entry := range entries {
			visited++
			name := entry.Name()
			if entry.IsDir() {
				if depth < 4 {
					walk(filepath.Join(dir, name), depth+1)
				}
				continue
			}
			if strings.HasSuffix(name, ".downloadInProgress") || strings.HasSuffix(name, ".incomplete") {
				if info, e := entry.Info(); e == nil {
					total += info.Size()
					found = true
				}
			}
		}
	}
	for _, root := range roots {
		walk(root, 0)
	}
	return total, found
}

func readyMarker(name string) (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(p, "intelli", "ready-"+name), nil
}

// ModelReady reports whether this model started successfully on this machine before, which means it is cached.
func ModelReady(name string) bool {
	p, e := readyMarker(name)
	if e != nil {
		return false
	}
	_, e = os.Stat(p)
	return e == nil
}

// MarkModelReady records that the model was downloaded and started.
func MarkModelReady(name string) {
	p, e := readyMarker(name)
	if e != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(p), 0700) == nil {
		_ = os.WriteFile(p, []byte("ok\n"), 0600)
	}
}

func humanBytes(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return fmt.Sprintf("%.1f GB", float64(n)/1e9)
	case n >= 1_000_000:
		return fmt.Sprintf("%.0f MB", float64(n)/1e6)
	}
	return fmt.Sprintf("%d KB", n/1000)
}

// startStatus turns what llama.cpp does silently into one line of progress.
type startStatus struct {
	out        io.Writer
	terminal   bool
	name       string
	roots      []string
	begin      time.Time
	lastSize   int64
	lastAt     time.Time
	rate       float64
	sawDL      bool
	lastKind   string
	lastPrint  time.Time
	printedAny bool
}

func newStartStatus(name string) *startStatus {
	if StatusOut == nil {
		return nil
	}
	f, isFile := StatusOut.(*os.File)
	return &startStatus{out: StatusOut, terminal: isFile && IsTerminal(f), name: name, roots: cacheRoots(), begin: time.Now()}
}

// tick returns true when download progress was made since the previous call.
func (s *startStatus) tick(now time.Time) bool {
	if s == nil {
		return false
	}
	size, downloading := downloadingBytes(s.roots...)
	progressed := false
	var line, kind string
	switch {
	case downloading:
		s.sawDL = true
		if s.lastAt.IsZero() {
			s.lastAt, s.lastSize = now, size
		}
		if size > s.lastSize {
			progressed = true
		}
		if dt := now.Sub(s.lastAt).Seconds(); dt >= 3 {
			s.rate = float64(size-s.lastSize) / dt
			s.lastAt, s.lastSize = now, size
		}
		kind = "download"
		total := ModelApproxBytes[s.name]
		line = "Downloading the model: " + humanBytes(size)
		if total > 0 {
			pct := int(float64(size) / float64(total) * 100)
			if pct > 99 {
				pct = 99
			}
			line += " of about " + humanBytes(total) + fmt.Sprintf(" (%d%%)", pct)
		}
		if s.rate > 0 {
			line += ", " + humanBytes(int64(s.rate)) + "/s"
		}
	case s.sawDL || now.Sub(s.begin) > 10*time.Second:
		kind = "load"
		line = "Loading the model into memory (first start can take a minute)..."
	default:
		kind = "start"
		line = "Starting the local AI runtime..."
	}
	line += fmt.Sprintf(" [%s]", now.Sub(s.begin).Round(time.Second))
	if s.terminal {
		fmt.Fprintf(s.out, "\r%-100s", line)
		s.printedAny = true
	} else if kind != s.lastKind || now.Sub(s.lastPrint) > 30*time.Second {
		fmt.Fprintln(s.out, line)
		s.lastPrint = now
	}
	s.lastKind = kind
	return progressed
}

func (s *startStatus) done(ok bool) {
	if s == nil {
		return
	}
	if s.terminal && s.printedAny {
		fmt.Fprintf(s.out, "\r%-100s\r", "")
	}
	if ok {
		fmt.Fprintln(s.out, "Model ready.")
	}
}
