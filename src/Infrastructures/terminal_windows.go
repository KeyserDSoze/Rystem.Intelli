//go:build windows

package infrastructures

import (
	"os"
	"unsafe"
)

// IsTerminal reports whether f is an interactive console.
func IsTerminal(f *os.File) bool {
	var mode uint32
	r, _, _ := kernel32.NewProc("GetConsoleMode").Call(f.Fd(), uintptr(unsafe.Pointer(&mode)))
	return r != 0
}

// DiscardTerminalInput drops console input typed ahead and not yet read.
func DiscardTerminalInput(f *os.File) {
	_, _, _ = kernel32.NewProc("FlushConsoleInputBuffer").Call(f.Fd())
}
