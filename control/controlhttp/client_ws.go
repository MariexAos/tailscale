// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !js

package controlhttp

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/netip"
	"net/url"

	"github.com/coder/websocket"
	"tailscale.com/control/controlbase"
	"tailscale.com/control/controlhttp/controlhttpcommon"
	"tailscale.com/net/wsconn"
)

// dialURLWebSocket establishes a control protocol connection over WebSocket.
// This is used when wireproto.ControlUseWebSocket is true, typically when
// behind an HTTP reverse proxy (e.g. APISIX) that cannot transparently
// proxy HTTP Upgrade+Hijack but can proxy standard WebSocket connections.
func (a *Dialer) dialURLWebSocket(ctx context.Context, u *url.URL, _ netip.Addr, _ string) (*ClientConn, error) {
	init, cont, err := controlbase.ClientDeferred(a.MachineKey, a.ControlKey, a.ProtocolVersion)
	if err != nil {
		return nil, err
	}

	wsScheme := "ws"
	if u.Scheme == "https" {
		wsScheme = "wss"
	}
	wsURL := &url.URL{
		Scheme: wsScheme,
		Host:   u.Host,
		Path:   u.Path,
		RawQuery: url.Values{
			controlhttpcommon.HandshakeHeaderName: []string{base64.StdEncoding.EncodeToString(init)},
		}.Encode(),
	}

	if a.Logf != nil {
		a.Logf("controlhttp: dialing WebSocket %s", wsURL.String())
	}

	wsConn, _, err := websocket.Dial(ctx, wsURL.String(), &websocket.DialOptions{
		Subprotocols: []string{controlhttpcommon.UpgradeHeaderValue},
	})
	if err != nil {
		return nil, fmt.Errorf("WebSocket dial to %s: %w", wsURL.Host, err)
	}

	netConn := wsconn.NetConn(context.Background(), wsConn, websocket.MessageBinary, wsURL.String())

	cbConn, err := cont(ctx, netConn)
	if err != nil {
		netConn.Close()
		return nil, fmt.Errorf("noise handshake over WebSocket: %w", err)
	}

	return &ClientConn{
		Conn: cbConn,
	}, nil
}

// wsConnWrapper wraps a websocket net.Conn to implement the interface
// needed by controlbase, providing LocalAddr and RemoteAddr.
type wsConnWrapper struct {
	net.Conn
	remoteAddr string
}
