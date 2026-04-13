// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !(js || linux || darwin)

package derphttp

const canWebsockets = false
