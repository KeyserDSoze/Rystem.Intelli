package infrastructures

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Business"
	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

type bounded struct {
	mu sync.Mutex
	s  string
}

func (b *bounded) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.s += string(p)
	if len(b.s) > 16000 {
		b.s = b.s[len(b.s)-16000:]
	}
	return len(p), nil
}
func (b *bounded) String() string { b.mu.Lock(); defer b.mu.Unlock(); return b.s }

// Shell runs one script in one dialect. The zero Dialect is the dialect of the
// current environment (see CurrentEnvironment); fixed recipes pin ShellBash.
type Shell struct {
	Timeout time.Duration
	Dialect domains.Shell
}

func (s Shell) dialect() domains.Shell {
	if s.Dialect != "" {
		return s.Dialect
	}
	return CurrentEnvironment().Execution
}

func hasTerminal() bool { return IsTerminal(os.Stdin) }

func unsafeScript(script string) bool {
	return strings.IndexFunc(script, func(r rune) bool {
		return r != '\n' && r != '\t' && (unicode.IsControl(r) || unicode.In(r, unicode.Cf))
	}) >= 0
}

// unixEnvironment is the minimal fixed environment for Bash, Zsh and PowerShell on Unix.
func unixEnvironment() []string {
	env := []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/bin:/opt/homebrew/bin", "HOME=" + os.Getenv("HOME"), "LANG=C.UTF-8", "TERM=" + os.Getenv("TERM")}
	if runtimeDir := userRuntimeDir(); runtimeDir != "" {
		env = append(env, "XDG_RUNTIME_DIR="+runtimeDir)
	}
	return env
}

// windowsEnvironment keeps what Windows tools need but drops credentials.
func windowsEnvironment() []string {
	out := []string{}
	for _, kv := range os.Environ() {
		name := strings.ToUpper(strings.SplitN(kv, "=", 2)[0])
		if strings.Contains(name, "TOKEN") || strings.Contains(name, "API_KEY") || strings.Contains(name, "SECRET") || strings.Contains(name, "PASSWORD") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func scriptEnvironment() []string {
	if runtime.GOOS == "windows" {
		return windowsEnvironment()
	}
	return unixEnvironment()
}

func powershellExe() string {
	if p, e := exec.LookPath("pwsh"); e == nil {
		return p
	}
	if runtime.GOOS == "windows" {
		if root := os.Getenv("SystemRoot"); root != "" {
			p := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
			if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() {
				return p
			}
		}
	}
	return ""
}

func cmdExe() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	if root := os.Getenv("SystemRoot"); root != "" {
		p := filepath.Join(root, "System32", "cmd.exe")
		if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() {
			return p
		}
	}
	return ""
}

func unixShell(name string) string {
	if p := fixedBin(name); p != "" {
		return p
	}
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		p := filepath.Join(dir, name)
		if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() && st.Mode().Perm()&0111 != 0 {
			return p
		}
	}
	return ""
}

// encodePowerShell returns the base64 UTF-16LE form used by -EncodedCommand,
// which avoids every command-line quoting rule.
func encodePowerShell(script string) string {
	units := utf16.Encode([]rune(script))
	raw := make([]byte, 0, len(units)*2)
	for _, u := range units {
		raw = append(raw, byte(u), byte(u>>8))
	}
	return base64.StdEncoding.EncodeToString(raw)
}

const powershellPreamble = "$ErrorActionPreference='Stop'\n$global:LASTEXITCODE=0\n"
const powershellEpilogue = "\nif($LASTEXITCODE){exit $LASTEXITCODE}"

// buildCommand prepares the process for a dialect; cleanup removes temporary files.
func buildCommand(ctx context.Context, d domains.Shell, script string) (*exec.Cmd, func(), error) {
	none := func() {}
	switch d {
	case domains.ShellBash, domains.ShellZsh:
		bin := unixShell(string(d))
		if bin == "" {
			return nil, none, fmt.Errorf("%s unavailable", d)
		}
		cmd := exec.CommandContext(ctx, bin, "-e", "-o", "pipefail", "-c", script)
		cmd.Env = unixEnvironment()
		return cmd, none, nil
	case domains.ShellPowerShell:
		bin := powershellExe()
		if bin == "" {
			return nil, none, fmt.Errorf("PowerShell unavailable")
		}
		cmd := exec.CommandContext(ctx, bin, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodePowerShell(powershellPreamble+script+powershellEpilogue))
		cmd.Env = scriptEnvironment()
		return cmd, none, nil
	case domains.ShellCmd:
		bin := cmdExe()
		if bin == "" {
			return nil, none, fmt.Errorf("cmd.exe unavailable")
		}
		dir, e := os.MkdirTemp("", "intelli-cmd-")
		if e != nil {
			return nil, none, e
		}
		cleanup := func() { _ = os.RemoveAll(dir) }
		file := filepath.Join(dir, "step.cmd")
		body := "@echo off\r\n" + strings.ReplaceAll(strings.ReplaceAll(script, "\r", ""), "\n", "\r\n") + "\r\n"
		if e = os.WriteFile(file, []byte(body), 0600); e != nil {
			cleanup()
			return nil, none, e
		}
		cmd := exec.CommandContext(ctx, bin, "/d", "/c", file)
		cmd.Env = scriptEnvironment()
		return cmd, cleanup, nil
	}
	return nil, none, fmt.Errorf("unsupported shell %q", d)
}

func (s Shell) Run(ctx context.Context, script string) domains.Result {
	if unsafeScript(script) {
		return domains.Result{Exit: 2, Output: "Unsafe control characters in script"}
	}
	if IsPrivileged() {
		return domains.Result{Exit: 1, Output: "Refusing root or Administrator execution"}
	}
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	d := s.dialect()
	if e := CheckSyntaxFor(ctx, d, script); e != nil {
		if ctx.Err() != nil {
			return domains.Result{Exit: 124, Output: ctx.Err().Error()}
		}
		return domains.Result{Exit: 2, Output: e.Error()}
	}
	cmd, cleanup, e := buildCommand(ctx, d, script)
	defer cleanup()
	if e != nil {
		return domains.Result{Exit: 127, Output: e.Error()}
	}
	configureCancellation(cmd, !hasTerminal() || !business.ReviewRequiredFor(d, script))
	// No stdin forwarding: sudo uses its native controlling terminal, never a captured password.
	var b bounded
	cmd.Stdout = &b
	cmd.Stderr = &b
	err := cmd.Run()
	if ctx.Err() != nil {
		return domains.Result{Exit: 124, Output: fmt.Sprintf("%s\nExecution interrupted: %v", b.String(), ctx.Err())}
	}
	if err == nil {
		return domains.Result{Exit: 0, Output: b.String()}
	}
	code := 1
	if x, ok := err.(*exec.ExitError); ok {
		code = x.ExitCode()
	}
	return domains.Result{Exit: code, Output: fmt.Sprintf("%s\n%v", b.String(), err)}
}

// powershellParse reads the script from stdin and reports parser errors only; nothing is executed.
const powershellParse = "$s=[Console]::In.ReadToEnd();$t=$null;$e=$null;[void][System.Management.Automation.Language.Parser]::ParseInput($s,[ref]$t,[ref]$e);if($e -and $e.Count){$e|ForEach-Object{$_.Message};exit 2};exit 0"

// CheckSyntaxFor parses a script for a dialect without running it. cmd.exe has
// no parse-only mode, so cmd scripts are only checked for emptiness here and rely on review.
func CheckSyntaxFor(ctx context.Context, d domains.Shell, script string) error {
	if strings.TrimSpace(script) == "" {
		return fmt.Errorf("empty script")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	switch d {
	case domains.ShellBash, domains.ShellZsh:
		bin := unixShell(string(d))
		if bin == "" {
			return fmt.Errorf("%s unavailable", d)
		}
		cmd = exec.CommandContext(ctx, bin, "-n")
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
	case domains.ShellPowerShell:
		bin := powershellExe()
		if bin == "" {
			return fmt.Errorf("PowerShell unavailable")
		}
		cmd = exec.CommandContext(ctx, bin, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", powershellParse)
		cmd.Env = scriptEnvironment()
	case domains.ShellCmd:
		return nil
	default:
		return fmt.Errorf("unsupported shell %q", d)
	}
	cmd.Stdin = strings.NewReader(script)
	var out bounded
	cmd.Stdout = &out
	cmd.Stderr = &out
	if e := cmd.Run(); e != nil {
		return fmt.Errorf("%s syntax check failed: %s", d.Label(), clean(out.String(), 220))
	}
	return nil
}

// CheckSyntax parses a script in the dialect of the current environment.
func CheckSyntax(ctx context.Context, script string) error {
	return CheckSyntaxFor(ctx, CurrentEnvironment().Execution, script)
}

// CheckBashSyntax is for fixed Bash recipes and procedures, whatever the user's shell.
func CheckBashSyntax(ctx context.Context, script string) error {
	return CheckSyntaxFor(ctx, domains.ShellBash, script)
}
