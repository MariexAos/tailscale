// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package cli

import (
	"context"
	"flag"

	"github.com/peterbourgon/ff/v3/ffcli"
)

var routecheckCmd = &ffcli.Command{
	Name:       "routecheck",
	ShortUsage: "tailscale routecheck",
	ShortHelp:  "Print a reachability report for routes with multiple paths",
	Exec:       runRoutecheck,
	FlagSet:    routecheckFlagSet,
}

var routecheckFlagSet = func() *flag.FlagSet {
	fs := newFlagSet("routecheck")
	return fs
}

var routecheckArgs struct {
	format string
}

func runRoutecheck(ctx context.Context, args []string) error {
	return nil
}
