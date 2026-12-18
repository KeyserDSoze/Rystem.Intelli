//go:build !windows

package infrastructures

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const openNoFollow = syscall.O_NOFOLLOW
const openNonBlock = syscall.O_NONBLOCK

// OpenNonBlock lets a command read a user-named path without hanging on a FIFO.
const OpenNonBlock = openNonBlock

// IsPrivileged reports a privileged account (root on Unix); Intelli refuses to run as one.
func IsPrivileged() bool { return os.Geteuid() == 0 }

func ownedByCurrentUser(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Uid == uint32(os.Geteuid())
}

func privateMode(m os.FileMode) bool { return m.Perm()&0077 == 0 }

func lockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

func unlockFile(f *os.File) { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }

// Only detached jobs are put in a separate process group; interactive sudo must retain its terminal.
func configureCancellation(cmd *exec.Cmd, detached bool) {
	if detached {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error {
			if cmd.Process == nil {
				return os.ErrProcessDone
			}
			e := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			if e == syscall.ESRCH {
				return os.ErrProcessDone
			}
			return e
		}
	}
	cmd.WaitDelay = 2 * time.Second
}

func userRuntimeDir() string {
	p := fmt.Sprintf("/run/user/%d", os.Geteuid())
	st, e := os.Stat(p)
	if e != nil || !st.IsDir() || !ownedByCurrentUser(st) {
		return ""
	}
	return p
}

// diskUsage reports used, total and user-available bytes of the filesystem holding path.
func diskUsage(path string) (used, total, avail float64, ok bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil || st.Bsize <= 0 || st.Bfree > st.Blocks || st.Bavail > st.Blocks {
		return 0, 0, 0, false
	}
	unit := float64(st.Bsize)
	return float64(st.Blocks-st.Bfree) * unit, float64(st.Blocks) * unit, float64(st.Bavail) * unit, true
}

// replaceExecutable atomically swaps the staged file into place (same directory).
func replaceExecutable(staged, target string) error { return os.Rename(staged, target) }
