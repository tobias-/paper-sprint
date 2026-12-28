package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/kong"
	"github.com/tobias-/paper-sprint/internal/brother"
)

func TestPrintAddress(t *testing.T) {
	for host, want := range map[string]string{
		"printer.local": "printer.local:9100",
		"2001:db8::1":   "[2001:db8::1]:9100",
	} {
		var cmd printCmd
		parser, err := kong.New(&cmd)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parser.Parse([]string{"--host", host, "document.pdf"}); err != nil || cmd.address() != want {
			t.Fatalf("got %q, want %q: %v", cmd.address(), want, err)
		}
	}
}

func TestPrintUsage(t *testing.T) {
	for _, args := range [][]string{
		{"print", "--host=printer"}, {"print", "file.pdf"},
		{"print", "--host=", "file.pdf"}, {"print", "--host= ", "file.pdf"},
		{"print", "--host=0.0.0.0", "file.pdf"}, {"print", "--host=::", "file.pdf"},
		{"print", "--host=printer:9100", "file.pdf"}, {"print", "--host=ipp://secret@printer", "file.pdf"},
		{"print", "--host=printer", "--port=0", "file.pdf"},
		{"print", "--host=printer", "--port=-1", "file.pdf"},
		{"print", "--host=printer", "--port=65536", "file.pdf"},
		{"print", "--host=printer", "--port=http", "file.pdf"},
		{"print", "--host=printer", "--port=", "file.pdf"},
		{"print", "--usb=/dev/usb/lp0"}, {"print", "--usb=", "file.pdf"},
		{"print", "--usb=/dev/usb/lp0", "--host=printer", "file.pdf"},
		{"print", "--usb=/dev/usb/lp0", "--port=9100", "file.pdf"},
		{"print", "--usb=/dev/usb/lp0", "--port=9000", "file.pdf"},
		{"print", "--usb=/dev/usb/lp", "file.pdf"}, {"print", "--usb=/tmp/secret", "file.pdf"},
		{"print", "--usb=/dev/usb/lp0/../lp1", "file.pdf"},
		{"read", "--usb=/dev/usb/lp0", "file.pdf"}, {"convert", "--usb=/dev/usb/lp0", "file.pdf"},
		{"read", "--host=printer", "file.pdf"}, {"convert", "--host=printer", "file.pdf"},
	} {
		var out, diag bytes.Buffer
		code := BuildInfo{}.Run(t.Context(), args, &out, &diag, func(int) { t.Fatal("unexpected exit") })
		if code != 2 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "secret") {
			t.Errorf("%v returned %d: %q %q", args, code, out.String(), diag.String())
		}
	}
}

func TestUSBPrintAddress(t *testing.T) {
	var cmd printCmd
	parser, err := kong.New(&cmd)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Parse([]string{"--usb", "/dev/usb/lp12", "document.pdf"}); err != nil {
		t.Fatal(err)
	}
	if cmd.USB == nil || *cmd.USB != "/dev/usb/lp12" || cmd.Host != "" || cmd.Port != nil {
		t.Fatalf("unexpected USB destination: %+v", cmd)
	}
}

func printTestPDF(ctx context.Context, t *testing.T) string {
	t.Helper()
	if os.Getenv("BRLASER_FILTER") == "" {
		if _, err := os.Stat("/usr/lib/cups/filter/rastertobrlaser"); errors.Is(err, os.ErrNotExist) {
			t.Skip("install brlaser or set BRLASER_FILTER for integration test")
		}
	}
	file := filepath.Join(t.TempDir(), "private document.pdf")
	gs := exec.CommandContext(ctx, "gs", "-q", "-sDEVICE=pdfwrite", "-o", file, "-c", "100 100 80 40 rectfill showpage")
	if data, err := gs.CombinedOutput(); err != nil {
		t.Fatalf("generate PDF: %v: %s", err, data)
	}
	return file
}

func TestPrintUSBUnavailable(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	file := printTestPDF(ctx, t)
	// Use a number outside the Linux USB minor range. Do not send a test job
	// to an attached printer.
	const device = "/dev/usb/lp99999"
	var out, diag bytes.Buffer
	args := []string{"-v", "--trace-exporter=console", "print", "--usb=" + device, file}
	code := BuildInfo{}.Run(ctx, args, &out, &diag, func(int) { t.Fatal("unexpected exit") })
	if code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "USB print") ||
		!strings.Contains(diag.String(), "span=print ") || !strings.Contains(diag.String(), "status=Error") ||
		strings.Contains(diag.String(), device) || strings.Contains(diag.String(), filepath.Base(file)) {
		t.Fatalf("unexpected USB failure: %d %q %q", code, out.String(), diag.String())
	}
}

func TestPrintLoopback(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	file := printTestPDF(ctx, t)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	job, err := brother.Convert(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	exit := func(int) { t.Fatal("unexpected exit") }
	code := BuildInfo{}.Run(ctx, []string{"convert", file}, &out, &diag, exit)
	if code != 0 || out.String() != fmt.Sprintf("Converted to %d bytes. No data sent.\n", len(job)) || diag.Len() != 0 {
		t.Fatalf("convert returned %d: %q %q", code, out.String(), diag.String())
	}
	out.Reset()

	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	addr := listener.Addr().(*net.TCPAddr)
	args := []string{"-v", "--trace-exporter=console", "print", "--host=" + addr.IP.String(), fmt.Sprintf("--port=%d", addr.Port), file}
	code = BuildInfo{}.Run(ctx, args, &out, &diag, exit)
	if code != 0 || out.String() != fmt.Sprintf("Sent %d bytes to printer.\n", len(job)) {
		t.Fatalf("status %d: %q %q", code, out.String(), diag.String())
	}
	if !strings.Contains(diag.String(), "span=print ") || !strings.Contains(diag.String(), "sending print job") ||
		strings.Contains(diag.String(), addr.IP.String()) || strings.Contains(diag.String(), filepath.Base(file)) {
		t.Fatalf("unexpected diagnostics: %s", diag.String())
	}
	deadline, _ := ctx.Deadline()
	if err := listener.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(conn)
	if err != nil || !bytes.Equal(got, job) {
		t.Fatalf("expected complete %d-byte job and EOF, received %d bytes: %v", len(job), len(got), err)
	}
}
