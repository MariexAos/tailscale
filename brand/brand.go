// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package brand centralizes user-visible product brand identifiers.
// All exported variables can be overridden at build time via -ldflags -X
// to support white-labeling the same source tree for multiple deployments.
//
// Design rule: this package contains only string constants. It must not
// import any other tailscale.com package, and it must not be imported by
// performance-critical hot paths (init only).
package brand

// User-facing names. These appear in CLI banners, version output, and the
// App field reported in Hostinfo to the control plane.
var (
	// DisplayName is the human-readable product name shown in GUIs and banners.
	DisplayName = "Purr"

	// AppName is the CLI program name (lower-case, used as argv[0] equivalent
	// in usage strings).
	AppName = "purr"

	// DaemonName is the daemon binary name.
	DaemonName = "purrd"

	// HostinfoApp is the value reported in Hostinfo.App to the control plane,
	// distinguishing this client build from upstream tailscale clients.
	HostinfoApp = "purr"
)

// Path conventions consumed by GUI installers and shell setup scripts.
// The daemon itself does not read these; paths are passed via flags
// (--socket, --state, --config). This is the single source of truth so
// the GUI, scripts, and packaging agree.
var (
	UnixSocketPath   = "/var/run/purr/purrd.sock"
	// macOS 走平台原生约定：app data 在 /Library/Application Support/Purr/，
	// 与 desktop client (`MacosServiceInstaller::DEFAULT_SOCKET`) 与
	// `local_api_http::default_socket_path()` 单一对齐。
	DarwinSocketPath = "/Library/Application Support/Purr/run/purrd.sock"
	LinuxStateFile   = "/var/lib/purr/purrd.state"
	DarwinStateFile  = "/Library/Application Support/Purr/purrd.state"
	WinPipePath      = `\\.\pipe\purr-purrd`
)

// System integration identifiers used by installer resource files
// (LaunchDaemon plist, systemd unit, NSIS Windows service registration).
var (
	BundleID   = "com.purr.daemon"
	WinSvcName = "PurrDaemon"
	WinSvcDesc = "Purr node agent"
)

// Network namespace.
var (
	// DNSSuffix is the suggested base_domain to configure on the control
	// plane (purrhub/headscale). The client reads the actual suffix from
	// the netmap, so this is purely a deployment convention.
	DNSSuffix = "mesh.lan"
)
