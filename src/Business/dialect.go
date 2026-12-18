package business

import (
	"strings"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

// dialectPrompt adapts the planning prompt to the script language. Bash (the
// default) is returned unchanged, so benchmarked Linux prompts stay identical.
func dialectPrompt(d domains.Shell, format string) string {
	switch d {
	case "", domains.ShellBash:
		return format
	}
	label := d.Label()
	format = strings.ReplaceAll(format, "Bash script", label+" script")
	if d == domains.ShellPowerShell || d == domains.ShellCmd {
		format = strings.ReplaceAll(format, "Use native sudo only when necessary", "Do not elevate privileges unless unavoidable (the agent never runs as Administrator)")
		format = strings.ReplaceAll(format, "service or user_service for active systemd unit", "service for a running Windows service name")
	}
	return format
}
