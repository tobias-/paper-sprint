// Package main provides the Paper Sprint CLI.
package main

import (
	"context"
	"os"

	"github.com/tobias-/paper-sprint/internal/cli"
	"github.com/tobias-/paper-sprint/internal/shutdown"
)

var (
	version  = "dev"
	revision = "unknown"
)

func main() {
	os.Exit(shutdown.Run(func(ctx context.Context) int {
		build := cli.BuildInfo{Version: version, Revision: revision}
		return build.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, os.Exit)
	}))
}
