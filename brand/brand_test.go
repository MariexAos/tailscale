// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package brand

import (
	"strings"
	"testing"
)

func TestNoUpstreamIdentifiers(t *testing.T) {
	// Make sure no brand string accidentally references the upstream
	// project name. If you're white-labeling and these checks fail,
	// override via -ldflags -X.
	checks := map[string]string{
		"DisplayName": DisplayName,
		"AppName":     AppName,
		"DaemonName":  DaemonName,
		"HostinfoApp": HostinfoApp,
		"BundleID":    BundleID,
		"WinSvcName":  WinSvcName,
		"WinSvcDesc":  WinSvcDesc,
		"DNSSuffix":   DNSSuffix,
	}
	bad := []string{"tailscale", "Tailscale", "headscale", "Headscale", "ts.net"}
	for name, val := range checks {
		low := strings.ToLower(val)
		for _, b := range bad {
			if strings.Contains(low, strings.ToLower(b)) {
				t.Errorf("%s = %q contains upstream identifier %q", name, val, b)
			}
		}
	}
}

func TestDefaultsAreNonEmpty(t *testing.T) {
	all := map[string]string{
		"DisplayName":      DisplayName,
		"AppName":          AppName,
		"DaemonName":       DaemonName,
		"HostinfoApp":      HostinfoApp,
		"UnixSocketPath":   UnixSocketPath,
		"DarwinSocketPath": DarwinSocketPath,
		"LinuxStateFile":   LinuxStateFile,
		"DarwinStateFile":  DarwinStateFile,
		"WinPipePath":      WinPipePath,
		"BundleID":         BundleID,
		"WinSvcName":       WinSvcName,
		"WinSvcDesc":       WinSvcDesc,
		"DNSSuffix":        DNSSuffix,
	}
	for name, val := range all {
		if val == "" {
			t.Errorf("%s is empty", name)
		}
	}
}
