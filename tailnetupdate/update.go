package tailnetupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Config is what the caller (tailscaled) supplies once at startup.
type Config struct {
	// FeedURL is the HTTPS URL of the JSON manifest to poll.
	// If empty, Run is a no-op.
	FeedURL string

	// CurrentVersion is the version string of the running binary.
	// Update is applied only when manifest.Version != CurrentVersion.
	CurrentVersion string

	// BinaryPath is the absolute path of the running tailscaled binary.
	// Defaults to os.Executable() result.
	BinaryPath string

	// Interval between polls. Defaults to 1h.
	Interval time.Duration

	// MarkerDir holds the update-available status file (daemon-written, world-
	// readable). Defaults: /var/run/tailnet on unix, C:\ProgramData\Tailnet on
	// windows.
	MarkerDir string

	// TriggerDir is a world-writable directory (mode 1777 sticky on unix) where
	// the tray drops an empty file named "apply" to ask the daemon to perform
	// the update now. Kept separate from MarkerDir so that daemon-owned state
	// isn't user-writable. Defaults to $MarkerDir/triggers.
	TriggerDir string

	// Logf is an optional logger. Defaults to stdlib log.
	Logf func(format string, args ...any)
}

const (
	markerAvailable = "update-available"
	triggerApply    = "apply"
)

// Run blocks until ctx is done. It is safe to call Run from a goroutine at
// tailscaled startup; if FeedURL is empty it exits immediately.
func Run(ctx context.Context, cfg Config) {
	if cfg.FeedURL == "" {
		return
	}
	if cfg.Logf == nil {
		cfg.Logf = func(f string, a ...any) { fmt.Fprintf(os.Stderr, "tailnet-update: "+f+"\n", a...) }
	}
	if cfg.Interval <= 0 {
		cfg.Interval = time.Hour
	}
	if cfg.BinaryPath == "" {
		p, err := os.Executable()
		if err != nil {
			cfg.Logf("cannot determine own path: %v", err)
			return
		}
		cfg.BinaryPath = p
	}
	if cfg.MarkerDir == "" {
		cfg.MarkerDir = defaultMarkerDir()
	}
	if cfg.TriggerDir == "" {
		cfg.TriggerDir = filepath.Join(cfg.MarkerDir, "triggers")
	}
	if err := os.MkdirAll(cfg.MarkerDir, 0755); err != nil {
		cfg.Logf("marker dir: %v", err)
	}
	if err := os.MkdirAll(cfg.TriggerDir, 0755); err != nil {
		cfg.Logf("trigger dir: %v", err)
	}
	// Open the trigger dir for world-write (sticky bit on unix so only file
	// owners can unlink their own files). Best-effort: a chmod failure is not
	// fatal; the tray may still be able to write if the default ACL allows it.
	makeTriggerDirWritable(cfg.TriggerDir)

	// First check slightly delayed so daemon has time to fully start.
	t := time.NewTimer(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			cfg.tick(ctx)
			t.Reset(cfg.Interval)
		}
	}
}

func (c *Config) tick(ctx context.Context) {
	m, err := fetchManifest(ctx, c.FeedURL)
	if err != nil {
		c.Logf("fetch manifest: %v", err)
		return
	}
	if m.Version == c.CurrentVersion {
		_ = os.Remove(filepath.Join(c.MarkerDir, markerAvailable))
		return
	}
	target, ok := m.Targets[runtime.GOOS+"_"+runtime.GOARCH]
	if !ok {
		c.Logf("manifest has no target for %s_%s", runtime.GOOS, runtime.GOARCH)
		return
	}
	c.Logf("new version available: %s (current %s)", m.Version, c.CurrentVersion)
	if err := c.writeMarker(m, target); err != nil {
		c.Logf("write marker: %v", err)
	}

	// If the tray has already asked us to apply, do it now.
	trig := filepath.Join(c.TriggerDir, triggerApply)
	if _, err := os.Stat(trig); err == nil {
		_ = os.Remove(trig)
		if err := c.apply(ctx, m, target); err != nil {
			c.Logf("apply update: %v", err)
			return
		}
		// apply() should not return on success — it exits the process.
	}
}

func (c *Config) writeMarker(m *Manifest, t TargetInfo) error {
	payload := fmt.Sprintf("version=%s\npublished=%s\nurl=%s\nsha256=%s\n",
		m.Version, m.PublishedAt, t.URL, t.SHA256)
	return os.WriteFile(filepath.Join(c.MarkerDir, markerAvailable), []byte(payload), 0644)
}

// apply downloads the new binary, verifies sha256, swaps in place, and
// exits the process so launchd / SCM restart us.
func (c *Config) apply(ctx context.Context, m *Manifest, t TargetInfo) error {
	tmp, err := c.download(ctx, t)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer os.Remove(tmp)

	if err := swapBinary(c.BinaryPath, tmp); err != nil {
		return fmt.Errorf("swap: %w", err)
	}
	c.Logf("swap OK; new version %s. exiting to let service manager restart us", m.Version)
	_ = os.Remove(filepath.Join(c.MarkerDir, markerAvailable))
	// Let any pending log flush, then exit cleanly.
	go func() {
		time.Sleep(500 * time.Millisecond)
		os.Exit(0)
	}()
	return nil
}

func (c *Config) download(ctx context.Context, t TargetInfo) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", t.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "tailnet-updater/1")
	resp, err := (&http.Client{Timeout: 10 * time.Minute}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}

	dir := filepath.Dir(c.BinaryPath)
	f, err := os.CreateTemp(dir, ".tailscaled.new-*")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	w := io.MultiWriter(f, h)
	n, err := io.Copy(w, resp.Body)
	if err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	if t.Size > 0 && n != t.Size {
		os.Remove(f.Name())
		return "", fmt.Errorf("size mismatch: got %d want %d", n, t.Size)
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strEqualFold(got, t.SHA256) {
		os.Remove(f.Name())
		return "", fmt.Errorf("sha256 mismatch: got %s want %s", got, t.SHA256)
	}
	if err := os.Chmod(f.Name(), 0755); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func strEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}

