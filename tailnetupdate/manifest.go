// Package tailnetupdate implements self-update for the modified tailscaled
// against a simple JSON manifest hosted on GitHub Releases. It avoids the
// upstream clientupdate package entirely: no distsign, no track notion, no
// per-distro package-manager hooks — just "fetch JSON, sha256-verify, swap,
// restart".
package tailnetupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Manifest is the JSON shape published at the feed URL.
//
// Example:
//
//	{
//	  "version": "1.96.5-tailnet.2",
//	  "published_at": "2026-04-24T10:00:00Z",
//	  "targets": {
//	    "darwin_amd64":  {"url": "https://.../tailscaled-darwin-amd64",  "sha256": "abc...", "size": 12345678},
//	    "darwin_arm64":  {"url": "...", "sha256": "...", "size": ...},
//	    "windows_amd64": {"url": "...", "sha256": "...", "size": ...}
//	  }
//	}
type Manifest struct {
	Version     string                `json:"version"`
	PublishedAt string                `json:"published_at,omitempty"`
	Targets     map[string]TargetInfo `json:"targets"`
}

// TargetInfo describes one downloadable binary for a given GOOS_GOARCH.
type TargetInfo struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

func fetchManifest(ctx context.Context, url string) (*Manifest, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tailnet-updater/1")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest %s: status %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil, fmt.Errorf("manifest read: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("manifest decode: %w", err)
	}
	if m.Version == "" || len(m.Targets) == 0 {
		return nil, fmt.Errorf("manifest invalid: missing version or targets")
	}
	return &m, nil
}
