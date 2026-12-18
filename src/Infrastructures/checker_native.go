package infrastructures

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

var launchdPID = regexp.MustCompile(`"PID"\s*=\s*[0-9]+`)

// nativeCheck verifies typed checks on macOS and Windows. Targets were already
// validated against a conservative name pattern, so no quote or separator can
// reach the fixed command lines below. ok=false falls through to portable checks.
func nativeCheck(ctx context.Context, c domains.Check) (domains.Result, bool) {
	switch c.Kind {
	case "command":
		if _, e := exec.LookPath(c.Target); e != nil {
			return failCheck("executable not found"), true
		}
		return domains.Result{Output: "executable present"}, true
	case "service", "user_service":
		return nativeServiceCheck(ctx, c), true
	case "package":
		return nativePackageCheck(ctx, c.Target), true
	}
	return domains.Result{}, false
}

func nativeRun(ctx context.Context, name string, args ...string) (string, bool) {
	bin := nativeBin(name)
	if bin == "" {
		return "", false
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = scriptEnvironment()
	var out bounded
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err == nil
}

func nativeServiceCheck(ctx context.Context, c domains.Check) domains.Result {
	switch runtimeGOOS() {
	case "darwin":
		// A job is running only when launchd reports a PID for it.
		out, ok := nativeRun(ctx, "launchctl", "list", c.Target)
		if !ok || !launchdPID.MatchString(out) {
			return failCheck("launchd job not running")
		}
		return domains.Result{Output: "launchd job running"}
	case "windows":
		if c.Kind == "user_service" {
			return failCheck("user services are not supported on Windows; use service")
		}
		ps := powershellExe()
		if ps == "" {
			return failCheck("PowerShell unavailable")
		}
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(cctx, ps, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "(Get-Service -Name '"+c.Target+"' -ErrorAction Stop).Status")
		cmd.Env = scriptEnvironment()
		var out bounded
		cmd.Stdout = &out
		cmd.Stderr = &out
		if cmd.Run() != nil || strings.TrimSpace(out.String()) != "Running" {
			return failCheck("Windows service not running")
		}
		return domains.Result{Output: "Windows service running"}
	}
	return failCheck("service checks are not supported on this platform")
}

func nativePackageCheck(ctx context.Context, name string) domains.Result {
	switch runtimeGOOS() {
	case "darwin":
		if brew := nativeBrew(); brew != "" {
			cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(cctx, brew, "list", "--versions", "--", name)
			cmd.Env = scriptEnvironment()
			var out bounded
			cmd.Stdout = &out
			if cmd.Run() == nil && strings.TrimSpace(out.String()) != "" {
				return domains.Result{Output: "Homebrew package installed"}
			}
			return failCheck("Homebrew package not installed")
		}
		return failCheck("native package database unavailable")
	case "windows":
		for _, p := range []struct {
			name string
			args []string
		}{
			{"winget", []string{"list", "--id", name, "--exact", "--disable-interactivity", "--accept-source-agreements"}},
			{"choco", []string{"list", "--local-only", "--exact", name, "--limit-output"}},
		} {
			if out, ok := nativeRun(ctx, p.name, p.args...); ok && strings.Contains(strings.ToLower(out), strings.ToLower(name)) {
				return domains.Result{Output: p.name + " package installed"}
			}
		}
		return failCheck("package not found in winget or Chocolatey (not proof of absence)")
	}
	return failCheck("native package database unavailable")
}

func nativeBrew() string {
	for _, p := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		if _, e := exec.LookPath(p); e == nil {
			return p
		}
	}
	return ""
}
