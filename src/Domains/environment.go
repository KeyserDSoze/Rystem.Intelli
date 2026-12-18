package domains

import "fmt"

// Shell is the script dialect the model must write and the executor runs.
type Shell string

const (
	ShellBash       Shell = "bash"
	ShellZsh        Shell = "zsh"
	ShellPowerShell Shell = "powershell"
	ShellCmd        Shell = "cmd"
)

// Label is the human name used in messages and in the model prompt.
func (s Shell) Label() string {
	switch s {
	case ShellZsh:
		return "Zsh"
	case ShellPowerShell:
		return "PowerShell"
	case ShellCmd:
		return "cmd.exe batch"
	}
	return "Bash"
}

// Environment describes where Intelli runs. Invoking is the shell the user
// started Intelli from; Execution is the dialect scripts are written in and
// executed with. They differ until an executor exists for the invoking shell.
type Environment struct {
	OS        string // GOOS: linux, windows, darwin
	Arch      string // GOARCH
	Invoking  Shell
	Execution Shell
	Source    string // how Invoking was determined: override, parent, login-shell or default
}

// IsDefault is the historical Linux+Bash environment. Its prompt text must not
// change, because model benchmarks were measured with it.
func (e Environment) IsDefault() bool {
	return e.OS == "linux" && e.Execution == ShellBash
}

// PromptLine tells the model which operating system and dialect to target.
// It is empty for the default environment.
func (e Environment) PromptLine() string {
	if e.IsDefault() {
		return ""
	}
	return fmt.Sprintf("Environment: operating system %s (%s); write every script for %s only; the user started Intelli from %s (%s).", e.OS, e.Arch, e.Execution.Label(), e.Invoking.Label(), e.Source)
}
