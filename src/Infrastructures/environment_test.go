package infrastructures

import (
	"strings"
	"testing"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDetectInvokingShell(t *testing.T) {
	cases := []struct {
		goos, parent string
		env          map[string]string
		shell        domains.Shell
		source       string
	}{
		{"windows", "pwsh.exe", nil, domains.ShellPowerShell, "parent process"},
		{"windows", "CMD.EXE", nil, domains.ShellCmd, "parent process"},
		{"windows", "Code.exe", nil, domains.ShellPowerShell, "default"},
		{"windows", "cmd.exe", map[string]string{"INTELLI_SHELL": "powershell"}, domains.ShellPowerShell, "override"},
		{"linux", "bash", nil, domains.ShellBash, "parent process"},
		{"linux", "-zsh", nil, domains.ShellZsh, "parent process"},
		{"linux", "sshd", map[string]string{"SHELL": "/usr/bin/zsh"}, domains.ShellZsh, "login shell"},
		{"linux", "", nil, domains.ShellBash, "default"},
		{"darwin", "login", nil, domains.ShellZsh, "default"},
		{"darwin", "bash", nil, domains.ShellBash, "parent process"},
		{"linux", "bash", map[string]string{"INTELLI_SHELL": "evil; rm -rf /"}, domains.ShellBash, "parent process"},
	}
	for _, c := range cases {
		s, src := detectInvoking(c.goos, envOf(c.env), c.parent)
		if s != c.shell || src != c.source {
			t.Errorf("%s/%q/%v: got %s (%s), want %s (%s)", c.goos, c.parent, c.env, s, src, c.shell, c.source)
		}
	}
}

func everything(domains.Shell) bool { return true }
func nothing(domains.Shell) bool    { return false }

func TestPromptLineUnchangedForLinuxBash(t *testing.T) {
	for _, parent := range []string{"bash", "sh", ""} {
		e := DetectEnvironment("linux", "amd64", envOf(nil), parent, everything)
		if e.PromptLine() != "" || !e.IsDefault() {
			t.Fatalf("Linux+Bash prompt must stay identical to v0.0.12 (parent %q): %q", parent, e.PromptLine())
		}
	}
}

func TestExecutionShellFollowsInvokingShell(t *testing.T) {
	cases := []struct {
		goos, parent string
		have         func(domains.Shell) bool
		want         domains.Shell
	}{
		{"windows", "pwsh.exe", everything, domains.ShellPowerShell},
		{"windows", "cmd.exe", everything, domains.ShellCmd},
		{"windows", "bash.exe", everything, domains.ShellPowerShell},
		{"windows", "cmd.exe", nothing, domains.ShellPowerShell},
		{"linux", "pwsh", everything, domains.ShellPowerShell},
		{"linux", "pwsh", nothing, domains.ShellBash},
		{"darwin", "zsh", everything, domains.ShellZsh},
		{"darwin", "-zsh", nothing, domains.ShellBash},
		{"darwin", "bash", everything, domains.ShellBash},
		{"linux", "cmd", everything, domains.ShellBash},
	}
	for _, c := range cases {
		if got := DetectEnvironment(c.goos, "amd64", envOf(nil), c.parent, c.have).Execution; got != c.want {
			t.Errorf("%s/%s: got %s want %s", c.goos, c.parent, got, c.want)
		}
	}
}

func TestPromptLineNamesTheExecutionDialect(t *testing.T) {
	for goos, want := range map[string]string{"windows": "PowerShell", "darwin": "Zsh"} {
		parent := map[string]string{"windows": "pwsh", "darwin": "zsh"}[goos]
		line := DetectEnvironment(goos, "arm64", envOf(nil), parent, everything).PromptLine()
		if !strings.Contains(line, goos) || !strings.Contains(line, "write every script for "+want+" only") || !strings.Contains(line, "started Intelli from "+want) {
			t.Fatalf("%s: %q", goos, line)
		}
	}
}

func TestShellFromNameRejectsUnknown(t *testing.T) {
	for _, n := range []string{"", "fish", "python3", "bash;id"} {
		if s, ok := shellFromName(n); ok {
			t.Errorf("%q accepted as %s", n, s)
		}
	}
}
