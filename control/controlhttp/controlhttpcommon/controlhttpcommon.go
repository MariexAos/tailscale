// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package controlhttpcommon contains common constants for used
// by the controlhttp client and controlhttpserver packages.
package controlhttpcommon

import "tailscale.com/wireproto"

// UpgradeHeaderValue is the value of the Upgrade HTTP header used to
// indicate the control protocol.
var UpgradeHeaderValue = wireproto.ControlUpgradeValue

// HandshakeHeaderName is the HTTP request header that can
// optionally contain base64-encoded initial handshake
// payload, to save an RTT.
var HandshakeHeaderName = wireproto.ControlHandshakeHdr
