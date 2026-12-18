//go:build windows

package infrastructures

import (
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

const openNoFollow = 0
const openNonBlock = 0

// OpenNonBlock is unused on Windows (no FIFOs to hang on).
const OpenNonBlock = 0

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

// IsPrivileged reports an elevated Administrator token. If the token cannot be
// read the answer is "privileged", so the agent fails closed.
func IsPrivileged() bool {
	proc, err := syscall.GetCurrentProcess()
	if err != nil {
		return true
	}
	var token syscall.Token
	if syscall.OpenProcessToken(proc, syscall.TOKEN_QUERY, &token) != nil {
		return true
	}
	defer token.Close()
	var elevation, returned uint32
	const tokenElevation = 20
	r, _, _ := advapi32.NewProc("GetTokenInformation").Call(uintptr(token), tokenElevation, uintptr(unsafe.Pointer(&elevation)), 4, uintptr(unsafe.Pointer(&returned)))
	return r == 0 || elevation != 0
}

func ownedByCurrentUser(os.FileInfo) bool { return true }

// Windows has no POSIX mode bits; the state directory lives under the user's profile ACL.
func privateMode(os.FileMode) bool { return true }

func lockFile(f *os.File) error {
	var ov syscall.Overlapped
	const exclusiveFailImmediately = 3
	r, _, e := kernel32.NewProc("LockFileEx").Call(f.Fd(), exclusiveFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&ov)))
	if r == 0 {
		return e
	}
	return nil
}

func unlockFile(f *os.File) {
	var ov syscall.Overlapped
	_, _, _ = kernel32.NewProc("UnlockFileEx").Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&ov)))
}

func configureCancellation(cmd *exec.Cmd, detached bool) {
	if detached {
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000200} // CREATE_NEW_PROCESS_GROUP
		cmd.Cancel = func() error {
			if cmd.Process == nil {
				return os.ErrProcessDone
			}
			return cmd.Process.Kill()
		}
	}
	cmd.WaitDelay = 2 * time.Second
}

func userRuntimeDir() string { return "" }

func diskUsage(path string) (used, total, avail float64, ok bool) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, 0, false
	}
	var freeAvail, totalBytes, totalFree uint64
	r, _, _ := kernel32.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&freeAvail)), uintptr(unsafe.Pointer(&totalBytes)), uintptr(unsafe.Pointer(&totalFree)))
	if r == 0 || totalFree > totalBytes {
		return 0, 0, 0, false
	}
	return float64(totalBytes - totalFree), float64(totalBytes), float64(freeAvail), true
}

// replaceExecutable moves the running executable aside (Windows cannot overwrite
// it) and then puts the staged file in place; on failure the old one is restored.
func replaceExecutable(staged, target string) error {
	old := target + ".old"
	_ = os.Remove(old)
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		_ = os.Rename(old, target)
		return err
	}
	// Removal fails while the old image still runs; the next update removes it.
	_ = os.Remove(old)
	return nil
}
