// Package main provides the Paper Sprint CLI.
package main

import (
	"context"
	"os"

	"github.com/tobias-/paper-sprint/internal/cli"
	"github.com/tobias-/paper-sprint/internal/shutdown"
)

func main() {
	os.Exit(shutdown.Run(func(ctx context.Context) int {
		return cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, os.Exit)
	}))
}
