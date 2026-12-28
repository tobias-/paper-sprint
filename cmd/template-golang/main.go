// Package main provides the template CLI.
package main

import (
	"context"
	"os"

	"github.com/SourceForgery/template-golang/internal/shutdown"
)

func main() {
	os.Exit(shutdown.Run(func(ctx context.Context) int {
		return run(ctx, os.Args[1:], os.Stdout, os.Stderr, os.Exit)
	}))
}
