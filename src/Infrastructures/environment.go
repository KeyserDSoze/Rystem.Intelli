package infrastructures

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

// shellFromName maps a process or executable name to a dialect.
func shellFromName(name string) (domains.Shell, bool) {
	name = strings.ToLower(filepath.Base(strings.TrimSpace(name)))
	name = strings.TrimSuffix(name, ".exe")
	name = strings.TrimPrefix(name, "-")
	switch name {
	case "bash", "sh", "dash", "ash":
		return domains.ShellBash, true
	case "zsh":
		return domains.ShellZsh, true
	case "pwsh", "powershell", "powershell_ise":
		return domains.ShellPowerShell, true
	case "cmd":
		return domains.ShellCmd, true
	}
	return "", false
}

// detectInvoking decides which shell started Intelli. Order: explicit
// INTELLI_SHELL, parent process, login shell (Unix), platform default.
func detectInvoking(goos string, getenv func(string) string, parent string) (domains.Shell, string) {
	if s, ok := shellFromName(getenv("INTELLI_SHELL")); ok {
		return s, "override"
	}
	if s, ok := shellFromName(parent); ok {
		return s, "parent process"
	}
	if goos != "windows" {
		if s, ok := shellFromName(getenv("SHELL")); ok {
			return s, "login shell"
		}
		if goos == "darwin" {
			return domains.ShellZsh, "default"
		}
		return domains.ShellBash, "default"
	}
	return domains.ShellPowerShell, "default"
}

// executionShell picks the dialect scripts are written in: the invoking shell
// when it has an executor here, otherwise the platform's native shell.
func executionShell(goos string, invoking domains.Shell, have func(domains.Shell) bool) domains.Shell {
	if goos == "windows" {
		if invoking == domains.ShellCmd && have(domains.ShellCmd) {
			return domains.ShellCmd
		}
		return domains.ShellPowerShell
	}
	switch invoking {
	case domains.ShellPowerShell:
		if have(domains.ShellPowerShell) {
			return domains.ShellPowerShell
		}
	case domains.ShellZsh:
		if have(domains.ShellZsh) {
			return domains.ShellZsh
		}
	}
	return domains.ShellBash
}

// shellAvailable reports whether an interpreter for the dialect is installed.
func shellAvailable(d domains.Shell) bool {
	switch d {
	case domains.ShellBash, domains.ShellZsh:
		return unixShell(string(d)) != ""
	case domains.ShellPowerShell:
		return powershellExe() != ""
	case domains.ShellCmd:
		return cmdExe() != ""
	}
	return false
}

// DetectEnvironment is pure and testable; CurrentEnvironment supplies the real inputs.
func DetectEnvironment(goos, goarch string, getenv func(string) string, parent string, have func(domains.Shell) bool) domains.Environment {
	invoking, source := detectInvoking(goos, getenv, parent)
	return domains.Environment{OS: goos, Arch: goarch, Invoking: invoking, Execution: executionShell(goos, invoking, have), Source: source}
}

func CurrentEnvironment() domains.Environment {
	return DetectEnvironment(runtime.GOOS, runtime.GOARCH, os.Getenv, parentProcessName(), shellAvailable)
}

// parentProcessName reads the parent's command name where the platform exposes it cheaply.
func parentProcessName() string {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(os.Getppid()) + "/comm")
	if err != nil {
		return ""
	}
	return clean(string(b), 48)
}
