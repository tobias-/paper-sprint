package printer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestSend(t *testing.T) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	job := []byte("\x00\x1b@PJL\n\xff\f")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := Send(ctx, listener.Addr().String(), job); err != nil {
		t.Fatal(err)
	}
	if err := listener.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(conn)
	if err != nil || !bytes.Equal(got, job) {
		t.Fatalf("received %q, want %q and EOF: %v", got, job, err)
	}
}

func TestSendCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Send(ctx, "127.0.0.1:9100", []byte("job")); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestInterruptedWrite(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
	}{
		{"cancel", context.Canceled},
		{"deadline", context.DeadlineExceeded},
		{"disconnect", io.ErrClosedPipe},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				client, server := net.Pipe()
				defer func() { _ = server.Close() }()
				done := make(chan error, 1)
				go func() { done <- writeJob(ctx, client, []byte("job")) }()
				// net.Pipe has no buffer. Leave the last two bytes blocked.
				if _, err := io.ReadFull(server, make([]byte, 1)); err != nil {
					t.Fatal(err)
				}
				switch tc.want {
				case context.Canceled:
					cancel()
				case io.ErrClosedPipe:
					_ = server.Close()
				}
				// In the deadline case the virtual clock advances while blocked.
				if err := <-done; !errors.Is(err, tc.want) || !strings.Contains(err.Error(), "1 of 3 bytes") {
					t.Fatalf("got %v, want partial write with %v", err, tc.want)
				}
			})
		})
	}
}
