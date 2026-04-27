// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package wireproto holds the configurable wire-protocol identifiers
// (DERP framing, Noise upgrade path, HTTP headers, WebSocket subprotocol)
// used by the DERP relay and the TS2021 control connection. Values can
// be overridden at build time via -ldflags -X or at runtime via the
// matching environment variable so the same source tree can be deployed
// with different on-the-wire signatures per tenant.
package wireproto

import "os"

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func init() {
	if len(DERPMagic) != 8 {
		panic("wireproto: DERPMagic must be exactly 8 bytes")
	}
	if len(EarlyPayloadMagic) != 5 {
		panic("wireproto: EarlyPayloadMagic must be exactly 5 bytes")
	}
}

// DERP binary protocol layer.
var (
	// DERPMagic is sent in the FrameServerKey frame upon initial connection.
	// Must be exactly 8 bytes.
	DERPMagic = "SYNC\xf0\x9f\x94\x91"

	// DERPUpgradeHeader is the value of the HTTP Upgrade header for DERP connections.
	DERPUpgradeHeader = "websocket"

	// DERPFastStartHeader is the HTTP header that suppresses the server's HTTP response.
	DERPFastStartHeader = "X-Fast-Start"

	// DERPIdealNodeHeader is the HTTP header indicating the preferred DERP node.
	DERPIdealNodeHeader = "X-Prefer-Node"

	// DERPURLPath is the HTTP path for the DERP endpoint.
	DERPURLPath = "/relay"

	// DERPWSSubprotocol is the WebSocket subprotocol name for DERP.
	DERPWSSubprotocol = "relay-v1"
)

// Control plane (Noise/TS2021) protocol layer.
var (
	// ControlUpgradePath is the HTTP path for the Noise protocol upgrade.
	ControlUpgradePath = "/api/connect"

	// ControlUpgradeValue is the value of the HTTP Upgrade header for the control protocol.
	// Must NOT be "websocket" — the Noise protocol uses POST, but WebSocket requires GET.
	// APISIX's enable_websocket forwards any Upgrade header, not just "websocket".
	ControlUpgradeValue = "h2c-protocol"

	// ControlHandshakeHdr is the HTTP header carrying the base64-encoded Noise handshake.
	ControlHandshakeHdr = "X-Session-Init"
)

// Noise early payload magic.
var (
	// EarlyPayloadMagic is sent before the early Noise payload.
	// Must be exactly 5 bytes.
	EarlyPayloadMagic = "\xff\xff\xffSY"
)

// WebSocket mode flags. When enabled, connections use standard WebSocket
// instead of HTTP Upgrade+Hijack. Required for HTTP reverse proxies
// (APISIX, nginx) that cannot transparently proxy hijacked connections.
var (
	// ControlUseWebSocket forces the control protocol (Noise/TS2021) to
	// use WebSocket transport instead of POST+Upgrade+Hijack.
	// Set to "true" via -ldflags or override at runtime for reverse proxy deployments.
	ControlUseWebSocket = envOr("TS_CONTROL_USE_WEBSOCKET", "true") == "true"

	// DERPUseWebSocket forces DERP relay connections to use WebSocket
	// transport instead of HTTP Upgrade+Hijack.
	// Set to "true" via -ldflags or override at runtime for reverse proxy deployments.
	DERPUseWebSocket = envOr("TS_DERP_USE_WEBSOCKET", "true") == "true"
)
