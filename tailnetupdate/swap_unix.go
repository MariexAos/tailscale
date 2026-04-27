//go:build unix

package tailnetupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// swapBinary atomically replaces the running binary on disk. On unix
// we can rename(2) on top of a running executable — the process keeps
// the old inode until it exits, while any new exec reads the new file.
// Caller is expected to exit so launchd restarts the daemon.
func swapBinary(dst, src string) error {
	// Ensure src is on the same filesystem as dst so rename is atomic.
	if filepath.Dir(src) != filepath.Dir(dst) {
		return fmt.Errorf("src must be in same dir as dst; got %s vs %s", src, dst)
	}
	if runtime.GOOS == "darwin" {
		// macOS quarantines downloaded binaries; strip the xattr if present.
		// Ignore error — might not exist.
		_ = os.Remove(dst + ".old")
		if err := os.Rename(dst, dst+".old"); err != nil {
			return err
		}
	}
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		_ = os.Remove(dst + ".old")
	}
	return nil
}

func defaultMarkerDir() string {
	return "/var/run/tailnet"
}

// makeTriggerDirWritable chmods the directory to 1777 so any local user can
// drop an "apply" trigger file. The sticky bit prevents deleting others' files.
// Best-effort; errors are logged by the caller.
func makeTriggerDirWritable(dir string) {
	_ = os.Chmod(dir, 0o1777)
}
