// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package wireproto

import "testing"

func TestDERPMagicLength(t *testing.T) {
	if got := len(DERPMagic); got != 8 {
		t.Errorf("DERPMagic length = %d, want 8", got)
	}
}

func TestEarlyPayloadMagicLength(t *testing.T) {
	if got := len(EarlyPayloadMagic); got != 5 {
		t.Errorf("EarlyPayloadMagic length = %d, want 5", got)
	}
}

func TestNoOriginalIdentifiers(t *testing.T) {
	tests := []struct {
		name  string
		value string
		bad   string
	}{
		{"DERPUpgradeHeader", DERPUpgradeHeader, "DERP"},
		{"DERPURLPath", DERPURLPath, "/derp"},
		{"DERPWSSubprotocol", DERPWSSubprotocol, "derp"},
		{"ControlUpgradePath", ControlUpgradePath, "/ts2021"},
		{"ControlUpgradeValue", ControlUpgradeValue, "tailscale-control-protocol"},
		{"ControlHandshakeHdr", ControlHandshakeHdr, "X-Tailscale-Handshake"},
	}
	for _, tt := range tests {
		if tt.value == tt.bad {
			t.Errorf("%s = %q, must not match original identifier %q", tt.name, tt.value, tt.bad)
		}
	}
}

func TestDefaultsAreNonEmpty(t *testing.T) {
	vars := map[string]string{
		"DERPMagic":           DERPMagic,
		"DERPUpgradeHeader":   DERPUpgradeHeader,
		"DERPFastStartHeader": DERPFastStartHeader,
		"DERPIdealNodeHeader": DERPIdealNodeHeader,
		"DERPURLPath":         DERPURLPath,
		"DERPWSSubprotocol":   DERPWSSubprotocol,
		"ControlUpgradePath":  ControlUpgradePath,
		"ControlUpgradeValue": ControlUpgradeValue,
		"ControlHandshakeHdr": ControlHandshakeHdr,
		"EarlyPayloadMagic":   EarlyPayloadMagic,
	}
	for name, val := range vars {
		if val == "" {
			t.Errorf("%s is empty", name)
		}
	}
}
