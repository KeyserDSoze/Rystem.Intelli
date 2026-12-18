//go:build darwin

package infrastructures

import (
	"os"
	"syscall"
	"unsafe"
)

// IsTerminal reports whether f is an interactive terminal.
func IsTerminal(f *os.File) bool {
	var t syscall.Termios
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGETA), uintptr(unsafe.Pointer(&t)))
	return e == 0
}

// DiscardTerminalInput drops input typed ahead and not yet read, so keystrokes
// made before a confirmation was displayed cannot answer it.
func DiscardTerminalInput(f *os.File) {
	flush := 1 // FREAD
	_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCFLUSH), uintptr(unsafe.Pointer(&flush)))
}
