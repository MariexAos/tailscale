//go:build windows

package tailnetupdate

import (
	"fmt"
	"os"
	"path/filepath"
)

// swapBinary renames the currently-running tailscaled.exe aside, then moves
// the new binary into its place. Windows permits renaming a running .exe
// (MOVEFILE_REPLACE_EXISTING is not required — a plain Rename works when the
// source and destination are on the same volume, and the running image is
// held in memory by the OS until the process exits).
//
// Caller must exit so the Service Control Manager restarts the service.
// The MSI installs the Tailnet service with SERVICE_RESTART_ACTIONS that
// restart on any exit code, so `os.Exit(0)` is sufficient.
func swapBinary(dst, src string) error {
	if filepath.Dir(src) != filepath.Dir(dst) {
		return fmt.Errorf("src must be in same dir as dst; got %s vs %s", src, dst)
	}
	old := dst + ".old"
	_ = os.Remove(old) // in case a previous swap left one
	if err := os.Rename(dst, old); err != nil {
		return fmt.Errorf("rename old: %w", err)
	}
	if err := os.Rename(src, dst); err != nil {
		// best-effort rollback
		_ = os.Rename(old, dst)
		return fmt.Errorf("rename new: %w", err)
	}
	// dst.old is deleted on next successful update (or by installer/service next start).
	return nil
}

func defaultMarkerDir() string {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	return filepath.Join(pd, "Tailnet")
}

// makeTriggerDirWritable is a no-op on Windows; the installer (MSI) sets the
// %ProgramData%\Tailnet\triggers ACL at install time so Users have write
// access. Doing it here would require golang.org/x/sys/windows for a proper
// DACL edit, which we want to avoid as a runtime dependency.
func makeTriggerDirWritable(dir string) {}
