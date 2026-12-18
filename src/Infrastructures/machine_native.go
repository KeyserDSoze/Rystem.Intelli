package infrastructures

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Native (non-Linux) machine inventory. Commands are fixed, read-only and bounded.

var darwinTools = []string{"brew", "port", "git", "curl", "node", "npm", "python3", "pip3", "go", "docker", "podman", "pwsh", "zsh", "bash", "openchamber", "opencode"}
var windowsTools = []string{"winget", "choco", "scoop", "git", "curl", "node", "npm", "python", "pip", "go", "docker", "podman", "wsl", "pwsh", "openchamber", "opencode"}

func nativeBin(name string) string {
	if runtime.GOOS == "windows" {
		if p, e := exec.LookPath(name); e == nil {
			return p
		}
		return ""
	}
	for _, d := range []string{"/usr/bin", "/usr/sbin", "/bin", "/sbin"} {
		p := filepath.Join(d, name)
		if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() && st.Mode().Perm()&0111 != 0 {
			return p
		}
	}
	return ""
}

func quick(ctx context.Context, name string, args ...string) (string, bool) {
	bin := nativeBin(name)
	if bin == "" {
		return "", false
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = scriptEnvironment()
	var out bounded
	cmd.Stdout = &out
	if cmd.Run() != nil {
		return "", false
	}
	return out.String(), true
}

func parseSwVers(raw string) string {
	f := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok {
			f[strings.TrimSpace(k)] = clean(v, 60)
		}
	}
	if f["ProductName"] == "" && f["ProductVersion"] == "" {
		return "unknown"
	}
	return fmt.Sprintf("%s %s (build %s)", unknown(f["ProductName"]), unknown(f["ProductVersion"]), unknown(f["BuildVersion"]))
}

// parseVmStat returns bytes that can be reclaimed without swapping (free,
// inactive and speculative pages) and the page size.
func parseVmStat(raw string) (available, pageSize uint64, ok bool) {
	pageSize = 4096
	if i := strings.Index(raw, "page size of "); i >= 0 {
		if n, e := strconv.ParseUint(strings.Fields(raw[i+len("page size of "):])[0], 10, 64); e == nil && n > 0 {
			pageSize = n
		}
	}
	var pages uint64
	for _, line := range strings.Split(raw, "\n") {
		k, v, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		switch strings.TrimSpace(k) {
		case "Pages free", "Pages inactive", "Pages speculative":
			n, e := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(v), "."), 10, 64)
			if e != nil {
				return 0, 0, false
			}
			pages += n
			ok = true
		}
	}
	return pages * pageSize, pageSize, ok
}

func mibText(total, available uint64) string {
	if total == 0 || available > total {
		return "unknown"
	}
	const mib = 1024 * 1024
	return fmt.Sprintf("%d MiB used / %d MiB total (%d%%), %d MiB available", (total-available)/mib, total/mib, int(100*float64(total-available)/float64(total)), available/mib)
}

func parseLoadAvg(raw string) string {
	f := strings.Fields(strings.Trim(strings.TrimSpace(raw), "{}"))
	if len(f) < 3 {
		return "unknown"
	}
	return clean(strings.Join(f[:3], " "), 64)
}

type windowsInfo struct {
	Caption string `json:"caption"`
	Version string `json:"version"`
	Build   string `json:"build"`
	Arch    string `json:"arch"`
	TotalKB uint64 `json:"totalKB"`
	FreeKB  uint64 `json:"freeKB"`
	CPU     string `json:"cpu"`
	Load    *int   `json:"load"`
	Logical int    `json:"logical"`
}

func parseWindowsInfo(raw string) (windowsInfo, bool) {
	var w windowsInfo
	if json.Unmarshal([]byte(strings.TrimSpace(raw)), &w) != nil || w.Caption == "" {
		return windowsInfo{}, false
	}
	return w, true
}

const windowsQuery = "$o=Get-CimInstance Win32_OperatingSystem;$c=Get-CimInstance Win32_Processor|Select-Object -First 1;[pscustomobject]@{caption=$o.Caption;version=$o.Version;build=$o.BuildNumber;arch=$o.OSArchitecture;totalKB=[uint64]$o.TotalVisibleMemorySize;freeKB=[uint64]$o.FreePhysicalMemory;cpu=$c.Name;load=$c.LoadPercentage;logical=[int]$c.NumberOfLogicalProcessors}|ConvertTo-Json -Compress"

func toolsOnPath(names []string) string {
	found := []string{}
	for _, n := range names {
		if _, e := exec.LookPath(n); e == nil {
			found = append(found, n)
		}
	}
	return unknown(strings.Join(found, ", "))
}

func diskLine() string {
	root := "/"
	if runtime.GOOS == "windows" {
		root = os.Getenv("SystemDrive") + `\`
	}
	if used, total, avail, ok := diskUsage(root); ok {
		const g = 1024 * 1024 * 1024
		return fmt.Sprintf("System disk (%s): %.1f GiB used / %.1f GiB total; %.1f GiB user-available", root, used/g, total/g, avail/g)
	}
	return "System disk: unknown"
}

func darwinSnapshot(ctx context.Context) []string {
	lines := []string{}
	osText := "unknown"
	if out, ok := quick(ctx, "sw_vers"); ok {
		osText = parseSwVers(out)
	}
	kernel := "unknown"
	if out, ok := quick(ctx, "uname", "-r"); ok {
		kernel = unknown(clean(out, 60))
	}
	lines = append(lines, "OS: "+osText, "Kernel: Darwin "+kernel+"; architecture: "+runtime.GOARCH)
	cpuName := "unknown"
	if out, ok := quick(ctx, "sysctl", "-n", "machdep.cpu.brand_string"); ok {
		cpuName = unknown(clean(out, 80))
	}
	load := "unknown"
	if out, ok := quick(ctx, "sysctl", "-n", "vm.loadavg"); ok {
		load = parseLoadAvg(out)
	}
	lines = append(lines, fmt.Sprintf("CPU: %s; %d logical (Go-visible); load 1/5/15m %s", cpuName, runtime.NumCPU(), load))
	ram := "unknown"
	if mem, ok := quick(ctx, "sysctl", "-n", "hw.memsize"); ok {
		if total, e := strconv.ParseUint(strings.TrimSpace(mem), 10, 64); e == nil {
			if vm, ok := quick(ctx, "vm_stat"); ok {
				if avail, _, ok := parseVmStat(vm); ok {
					ram = mibText(total, avail)
				}
			}
			if ram == "unknown" {
				ram = fmt.Sprintf("%d MiB total; available/used unknown", total/(1024*1024))
			}
		}
	}
	lines = append(lines, "RAM: "+ram, diskLine(), "Common executables found on PATH: "+toolsOnPath(darwinTools))
	pkg := "Installed package database: unknown (not proof of absence)"
	if _, e := exec.LookPath("brew"); e == nil {
		pkg = "Installed package database: Homebrew present (list not enumerated; use brew list --versions to verify; not proof of absence)"
	}
	return append(lines, pkg, "Resource scope: host view via sysctl and vm_stat. Verify omitted packages and tools locally.")
}

func windowsSnapshot(ctx context.Context) []string {
	lines := []string{}
	info, ok := windowsInfo{}, false
	if ps := powershellExe(); ps != "" {
		c, cancel := context.WithTimeout(ctx, 20*time.Second)
		cmd := exec.CommandContext(c, ps, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", windowsQuery)
		cmd.Env = scriptEnvironment()
		var out bounded
		cmd.Stdout = &out
		if cmd.Run() == nil {
			info, ok = parseWindowsInfo(out.String())
		}
		cancel()
	}
	if ok {
		lines = append(lines,
			fmt.Sprintf("OS: %s (version %s build %s)", clean(info.Caption, 80), unknown(clean(info.Version, 30)), unknown(clean(info.Build, 20))),
			"Kernel: Windows NT "+unknown(clean(info.Version, 30))+"; architecture: "+runtime.GOARCH)
		load := "unknown"
		if info.Load != nil {
			load = strconv.Itoa(*info.Load) + "%"
		}
		lines = append(lines, fmt.Sprintf("CPU: %s; %d logical; processor load %s", unknown(clean(info.CPU, 80)), info.Logical, load))
		lines = append(lines, "RAM: "+mibText(info.TotalKB*1024, info.FreeKB*1024))
	} else {
		lines = append(lines, "OS: Windows (details unavailable; PowerShell inventory failed)", "Kernel: unknown; architecture: "+runtime.GOARCH,
			fmt.Sprintf("CPU: %d logical (Go-visible)", runtime.NumCPU()), "RAM: unknown")
	}
	priv := "standard user"
	if IsPrivileged() {
		priv = "elevated Administrator (Intelli refuses to run scripts like this)"
	}
	lines = append(lines, diskLine(), "Privileges: "+priv, "Common executables found on PATH: "+toolsOnPath(windowsTools),
		"Installed package database: unknown (winget/Chocolatey/Scoop lists are not enumerated; not proof of absence)",
		"Resource scope: host view via CIM. Verify omitted packages and tools locally.")
	return lines
}

// nativeSnapshot is the machine summary for platforms without /proc.
func nativeSnapshot(ctx context.Context) []string {
	switch runtime.GOOS {
	case "darwin":
		return darwinSnapshot(ctx)
	case "windows":
		return windowsSnapshot(ctx)
	}
	return []string{"OS: " + runtime.GOOS + " (unsupported platform); architecture: " + runtime.GOARCH}
}

func runtimeGOOS() string { return runtime.GOOS }
