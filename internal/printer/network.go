// Package printer sends encoded jobs to printers.
package printer

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"
)

// Send transmits a complete job over raw TCP. Success does not confirm physical printing.
func Send(ctx context.Context, host, port string, job []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return fmt.Errorf("connect to printer: %w", err)
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	n, err := conn.Write(job)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("send printer job (%d bytes written): %w", n, err)
	}
	if n != len(job) {
		return io.ErrShortWrite
	}
	return nil
}
