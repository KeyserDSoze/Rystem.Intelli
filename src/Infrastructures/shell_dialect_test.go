package infrastructures

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

func needShell(t *testing.T, d domains.Shell) {
	t.Helper()
	if !shellAvailable(d) {
		t.Skipf("%s is not installed", d.Label())
	}
	if IsPrivileged() {
		t.Skip("requires a non-privileged user")
	}
}

func TestPowerShellSyntaxCheck(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	ctx := context.Background()
	if e := CheckSyntaxFor(ctx, domains.ShellPowerShell, "Get-Date\nWrite-Output 'x'"); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"if (", "Write-Output 'unterminated", "foreach ($x in) {}"} {
		if e := CheckSyntaxFor(ctx, domains.ShellPowerShell, bad); e == nil || !strings.Contains(e.Error(), "PowerShell syntax check failed") {
			t.Errorf("%q accepted or wrong error: %v", bad, e)
		}
	}
}

func TestPowerShellSyntaxCheckNeverExecutes(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	marker := t.TempDir() + "/ran"
	if e := CheckSyntaxFor(context.Background(), domains.ShellPowerShell, "New-Item -ItemType File '"+marker+"'"); e != nil {
		t.Fatal(e)
	}
	if r := (Shell{Dialect: domains.ShellPowerShell}).Run(context.Background(), "Test-Path '"+marker+"'"); !strings.Contains(r.Output, "False") {
		t.Fatalf("the parse-only check created the file: %+v", r)
	}
}

func TestPowerShellRun(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	sh := Shell{Dialect: domains.ShellPowerShell}
	ctx := context.Background()
	if r := sh.Run(ctx, "Write-Output 'ciao àèì 日本'"); r.Exit != 0 || !strings.Contains(r.Output, "ciao àèì 日本") {
		t.Fatalf("output or encoding: %+v", r)
	}
	if r := sh.Run(ctx, "exit 3"); r.Exit != 3 {
		t.Fatalf("exit code not propagated: %+v", r)
	}
	if r := sh.Run(ctx, "throw 'boom'"); r.Exit == 0 || !strings.Contains(r.Output, "boom") {
		t.Fatalf("terminating error must fail: %+v", r)
	}
	if r := sh.Run(ctx, "Get-Item /definitely/not/here"); r.Exit == 0 {
		t.Fatalf("non-terminating error must fail (ErrorActionPreference=Stop): %+v", r)
	}
	native := "sh -c 'exit 7'"
	if runtime.GOOS == "windows" {
		native = "cmd /c exit 7"
	}
	if r := sh.Run(ctx, native); r.Exit != 7 {
		t.Fatalf("native exit code not propagated: %+v", r)
	}
	if r := sh.Run(ctx, "if ("); r.Exit != 2 || !strings.Contains(r.Output, "syntax") {
		t.Fatalf("syntax errors must stop before execution: %+v", r)
	}
}

func TestPowerShellQuotingIsNotInterpreted(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	r := (Shell{Dialect: domains.ShellPowerShell}).Run(context.Background(), "Write-Output \"a 'b' `\"c`\" $(1+1) %PATH% $env:NOPE_X\"")
	if r.Exit != 0 || !strings.Contains(r.Output, "a 'b' \"c\" 2 %PATH%") {
		t.Fatalf("%+v", r)
	}
}

func TestPowerShellEnvironmentDropsNothingOnUnixButNeverLeaksTokens(t *testing.T) {
	t.Setenv("INTELLI_GITHUB_TOKEN", "secret-value")
	t.Setenv("MY_API_KEY", "secret-value")
	for _, kv := range windowsEnvironment() {
		if strings.Contains(kv, "secret-value") {
			t.Fatalf("credential leaked into the Windows script environment: %q", strings.SplitN(kv, "=", 2)[0])
		}
	}
}

func TestZshSyntaxAndRun(t *testing.T) {
	needShell(t, domains.ShellZsh)
	ctx := context.Background()
	if e := CheckSyntaxFor(ctx, domains.ShellZsh, "if true; then echo ok; fi"); e != nil {
		t.Fatal(e)
	}
	if e := CheckSyntaxFor(ctx, domains.ShellZsh, "if true; then"); e == nil {
		t.Fatal("broken zsh accepted")
	}
	if r := (Shell{Dialect: domains.ShellZsh}).Run(ctx, "echo $ZSH_VERSION"); r.Exit != 0 || strings.TrimSpace(r.Output) == "" {
		t.Fatalf("not running in zsh: %+v", r)
	}
}

func TestBashDialectKeepsBehaviour(t *testing.T) {
	needShell(t, domains.ShellBash)
	sh := Shell{Dialect: domains.ShellBash}
	ctx := context.Background()
	if r := sh.Run(ctx, "echo hi"); r.Exit != 0 || strings.TrimSpace(r.Output) != "hi" {
		t.Fatalf("%+v", r)
	}
	if r := sh.Run(ctx, "false | true; false"); r.Exit != 1 {
		t.Fatalf("%+v", r)
	}
	if r := sh.Run(ctx, "echo \x1b[31m"); r.Exit != 2 {
		t.Fatalf("control characters must be refused: %+v", r)
	}
}

func TestCmdIsWindowsOnly(t *testing.T) {
	if cmdExe() != "" {
		t.Skip("running on Windows")
	}
	if r := (Shell{Dialect: domains.ShellCmd}).Run(context.Background(), "ver"); r.Exit == 0 {
		t.Fatalf("cmd must not run off Windows: %+v", r)
	}
}

func TestPowerShellSyntaxCheckKeepsNonAsciiIntact(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	ctx := context.Background()
	// Typographic quotes are string delimiters in PowerShell; they must reach the parser unmangled.
	if e := CheckSyntaxFor(ctx, domains.ShellPowerShell, "Write-Output “già fatto”"); e != nil {
		t.Fatal(e)
	}
	if e := CheckSyntaxFor(ctx, domains.ShellPowerShell, "Write-Output “già fatto"); e == nil {
		t.Fatal("an unterminated typographic string must be reported")
	}
}

func TestPowerShellRefusesScriptsBeyondTheCommandLineLimit(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	big := "Write-Output '" + strings.Repeat("x", maxPowerShellScript) + "'"
	if e := CheckSyntaxFor(context.Background(), domains.ShellPowerShell, big); e == nil || !strings.Contains(e.Error(), "exceeds") {
		t.Fatalf("%v", e)
	}
	if r := (Shell{Dialect: domains.ShellPowerShell}).Run(context.Background(), big); r.Exit == 0 {
		t.Fatalf("%+v", r)
	}
}

func TestPowerShellOutputIsPlainText(t *testing.T) {
	needShell(t, domains.ShellPowerShell)
	r := (Shell{Dialect: domains.ShellPowerShell}).Run(context.Background(), "Write-Progress -Activity x -Status y; Write-Output done")
	if r.Exit != 0 || strings.Contains(r.Output, "CLIXML") || strings.TrimSpace(r.Output) != "done" {
		t.Fatalf("progress records must not pollute output: %+v", r)
	}
}

func TestInspectCommandsAreFixedAndReadOnly(t *testing.T) {
	kinds := []string{"services", "processes", "ports", "containers", "disks"}
	for _, goos := range []string{"linux", "darwin", "windows"} {
		for _, kind := range kinds {
			name, args, ok := inspectCommand(goos, kind)
			if !ok || name == "" {
				t.Errorf("%s/%s has no diagnostic", goos, kind)
			}
			joined := strings.ToLower(strings.Join(args, " "))
			for _, bad := range []string{"remove-", "stop-", "set-", "kill", "restart", "delete", "start-"} {
				if strings.Contains(joined, bad) {
					t.Errorf("%s/%s is not read-only: %s", goos, kind, joined)
				}
			}
		}
		if _, _, ok := inspectCommand(goos, "processes; reboot"); ok {
			t.Errorf("%s accepted an arbitrary kind", goos)
		}
	}
}
