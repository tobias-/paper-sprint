// Package shutdown handles command cancellation on process signals.
package shutdown

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Run cancels the command on SIGINT or SIGTERM and returns its exit code
// after cleanup, overriding it with 130 or 143 when interrupted.
func Run(run func(context.Context) int) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	interrupted := make(chan int, 1)
	go func() {
		select {
		case sig := <-signals:
			code := 130
			if sig == syscall.SIGTERM {
				code = 143
			}
			interrupted <- code
			cancel()
		case <-ctx.Done():
		}
	}()
	code := run(ctx)
	select {
	case status := <-interrupted:
		return status
	default:
		return code
	}
}
