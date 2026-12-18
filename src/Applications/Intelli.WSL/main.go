package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

const defaultDistro = "Ubuntu-24.04"
const docsURL = "https://github.com/KeyserDSoze/Rystem.Intelli#Windows-ubuntu-on-wsl-2"
const wslScript = `name="$0"
binary="$HOME/.local/bin/intelli"
if [ "$name" = rystem ] && [ -x "$HOME/.local/bin/rystem" ]; then binary="$HOME/.local/bin/rystem"; fi
if [ ! -x "$binary" ]; then
  printf '%s\n' "Intelli is not installed in this WSL distribution." >&2
  printf '%s\n' "Install Intelli inside Ubuntu using the Linux instructions: ` + docsURL + `" >&2
  exit 127
fi
exec "$binary" "$@"`

func main() {
	os.Exit(run(os.Args, os.Getenv, os.Stdin, os.Stdout, os.Stderr, exec.LookPath))
}

type lookupFunc func(string) (string, error)
type envFunc func(string) string

func run(args []string, getenv envFunc, stdin io.Reader, stdout, stderr io.Writer, lookPath lookupFunc) int {
	distro := getenv("INTELLI_WSL_DISTRO")
	if distro == "" {
		distro = defaultDistro
	}
	if err := validateDistro(distro); err != nil {
		fmt.Fprintln(stderr, "Intelli WSL launcher:", err)
		return 2
	}
	wsl, err := lookPath("wsl.exe")
	if err != nil {
		fmt.Fprintf(stderr, "Intelli requires WSL 2 and an Ubuntu distribution. Install WSL and Ubuntu explicitly, then follow %s\n", docsURL)
		return 1
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Intelli WSL launcher: missing process arguments")
		return 2
	}
	name := linuxName(args[0])
	cmd := exec.Command(wsl, wslArguments(distro, name, args[1:])...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			if code := exit.ExitCode(); code >= 0 {
				return code
			}
		}
		fmt.Fprintln(stderr, "Intelli WSL launcher:", err)
		return 1
	}
	return 0
}

func linuxName(invoked string) string {
	name := filepath.Base(invoked)
	if strings.EqualFold(name, "rystem.exe") || strings.EqualFold(name, "rystem") {
		return "rystem"
	}
	return "intelli"
}

func validateDistro(distro string) error {
	if len(distro) > 128 || strings.TrimSpace(distro) == "" {
		return fmt.Errorf("INTELLI_WSL_DISTRO must name an installed WSL distribution (1–128 characters)")
	}
	for _, r := range distro {
		if unicode.IsControl(r) {
			return fmt.Errorf("INTELLI_WSL_DISTRO cannot contain control characters")
		}
	}
	return nil
}

func wslArguments(distro, invoked string, args []string) []string {
	// WSL invokes Bash with a constant script. User arguments are passed as
	// distinct positional arguments, never interpolated into shell source.
	wsl := []string{"--distribution", distro, "--exec", "bash", "-lc", wslScript, invoked}
	return append(wsl, args...)
}
