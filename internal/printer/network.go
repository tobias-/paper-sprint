// Package printer sends complete, printer-ready jobs over raw TCP or USB.
package printer

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"
)

const sendTimeout = 30 * time.Second

// Send uses a fresh TCP connection for one job. Success does not confirm that
// the printer processed the job. A partial write must never be retried.
func Send(ctx context.Context, address string, job []byte) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect to printer: %w", err)
	}
	return writeJob(ctx, conn, job)
}

func writeJob(ctx context.Context, conn net.Conn, job []byte) error {
	if err := ctx.Err(); err != nil {
		_ = conn.Close()
		return err
	}
	// DialContext stops watching ctx once connected. Closing the socket
	// interrupts a blocked write on cancellation or timeout.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	n, err := conn.Write(job)
	var closeErr error
	if stop() {
		closeErr = conn.Close()
	} else {
		err = ctx.Err() // The cancellation callback owns Close.
	}
	if err == nil && n != len(job) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return fmt.Errorf("send print job (%d of %d bytes written): %w", n, len(job), err)
	}
	if closeErr != nil {
		return fmt.Errorf("close printer connection: %w", closeErr)
	}
	return nil
}
