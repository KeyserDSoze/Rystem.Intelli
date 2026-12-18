//go:build linux

package infrastructures

import (
 "os"
 "syscall"
 "unsafe"
)
// tcflsh is the Linux TCFLSH ioctl request (the same value on amd64 and arm64).
const tcflsh=0x540B
// IsTerminal reports whether f is an interactive terminal.
func IsTerminal(f *os.File)bool{var t syscall.Termios;_,_,e:=syscall.Syscall(syscall.SYS_IOCTL,f.Fd(),uintptr(syscall.TCGETS),uintptr(unsafe.Pointer(&t)));return e==0}
// DiscardTerminalInput drops input typed ahead on a terminal and not yet read,
// so keystrokes made before a confirmation was displayed cannot answer it.
func DiscardTerminalInput(f *os.File){_,_,_=syscall.Syscall(syscall.SYS_IOCTL,f.Fd(),tcflsh,uintptr(syscall.TCIFLUSH))}
