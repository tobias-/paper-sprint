package printer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestUSBRejectsNonPrinters(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "lp0")
	missing := filepath.Join(dir, "lp1")
	link := filepath.Join(dir, "lp2")
	if err := os.WriteFile(file, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{file, missing, link, os.DevNull} {
		if err := SendUSB(t.Context(), path, []byte("job")); err == nil {
			t.Errorf("accepted non-printer %q", path)
		}
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "unchanged" {
		t.Fatalf("overwrote regular file: %q, %v", got, err)
	}
	if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created missing device: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := SendUSB(ctx, missing, []byte("job")); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before open, got %v", err)
	}
}

// Exercise the same nonblocking write and poll calls as usblp without
// touching a printer on the machine running the tests.
func usbPipe(t *testing.T) (reader *os.File, fd, capacity int) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = w.Close()
		_ = r.Close()
	})
	fd = int(w.Fd())
	if err := unix.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	capacity, err = unix.FcntlInt(uintptr(fd), unix.F_GETPIPE_SZ, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return r, fd, capacity
}

func TestUSBPartialWrites(t *testing.T) {
	r, fd, capacity := usbPipe(t)
	job := bytes.Repeat([]byte("\x00\x1b@PJL\n\xff\f"), capacity/2+1)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- writeUSB(ctx, fd, job) }()
	got := make([]byte, len(job))
	if _, err := io.ReadFull(r, got); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !bytes.Equal(got, job) {
		t.Fatalf("USB job differed or failed: %v", err)
	}
}

func TestUSBWaitsForFinalTransfer(t *testing.T) {
	_, fd, capacity := usbPipe(t)
	// All bytes fit in a single write but the full pipe is not writable
	// again. Reporting success before the deadline would skip the drain.
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	err := writeUSB(ctx, fd, make([]byte, capacity))
	if n, err := unix.IoctlGetInt(fd, unix.TIOCINQ); err != nil || n != capacity {
		t.Fatalf("queued %d of %d bytes: %v", n, capacity, err)
	}
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "wait for USB printer") {
		t.Fatalf("expected timeout during final transfer, got %v", err)
	}
}

func TestUSBInterruptedWrite(t *testing.T) {
	for _, action := range []string{"cancel", "disconnect"} {
		t.Run(action, func(t *testing.T) {
			r, fd, capacity := usbPipe(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- writeUSB(ctx, fd, make([]byte, 2*capacity)) }()
			// Receiving one byte establishes that the first write succeeded.
			if _, err := io.ReadFull(r, make([]byte, 1)); err != nil {
				t.Fatal(err)
			}
			if action == "cancel" {
				cancel()
			} else if err := r.Close(); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-done:
				if action == "cancel" && !errors.Is(err, context.Canceled) {
					t.Fatalf("expected cancellation, got %v", err)
				}
				if action == "disconnect" && (err == nil || !strings.Contains(err.Error(), "disconnected")) {
					t.Fatalf("expected disconnect, got %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("blocked USB write did not stop")
			}
		})
	}
}
