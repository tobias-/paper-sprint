package brother

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// twoPages draws different rectangles without relying on fonts or external files.
func twoPages() []byte {
	var doc bytes.Buffer
	doc.WriteString("%PDF-1.4\n")
	offsets := []int{}
	obj := func(body string) {
		offsets = append(offsets, doc.Len())
		fmt.Fprintf(&doc, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj("<< /Type /Pages /Count 2 /Kids [3 0 R 5 0 R] /MediaBox [0 0 595 842] /Resources << >> >>")
	for i := range 2 {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /Contents %d 0 R >>", 4+2*i))
		content := fmt.Sprintf("%d 100 80 40 re f\n", 100+200*i)
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content))
	}
	start := doc.Len()
	doc.WriteString("xref\n0 7\n0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&doc, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&doc, "trailer\n<< /Size 7 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", start)
	return doc.Bytes()
}

func TestConvert(t *testing.T) {
	if os.Getenv("BRLASER_FILTER") == "" {
		if _, err := os.Stat(defaultFilter); errors.Is(err, os.ErrNotExist) {
			t.Skip("install brlaser or set BRLASER_FILTER for integration test")
		}
	}
	job, err := Convert(t.Context(), twoPages())
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"@PJL SET PAPER = A4", "@PJL SET RESOLUTION = 600", "@PJL SET MEDIATYPE = PLAIN"} {
		if !bytes.Contains(job, []byte(marker)) {
			t.Errorf("missing %s", marker)
		}
	}
	if n := bytes.Count(job, []byte("1030M\f")); n != 2 {
		t.Fatalf("encoded %d pages", n)
	}
	if bad, err := Convert(t.Context(), []byte("%PDF-1.7\ntruncated")); err == nil || len(bad) != 0 {
		t.Fatal("malformed PDF returned a job")
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Convert(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestEncoderFailure(t *testing.T) {
	// Use the test binary as a successful but empty filter, or a failing process.
	for _, tc := range []struct{ name, render, filter string }{
		{"no renderer", "missing", "ok"}, {"renderer failure", "fail", "ok"}, {"driver failure", "ok", "fail"}, {"empty job", "ok", "ok"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			child := func(mode string) *exec.Cmd {
				if mode == "missing" {
					return exec.CommandContext(t.Context(), filepath.Join(t.TempDir(), "missing"))
				}
				cmd := exec.CommandContext(t.Context(), os.Args[0])
				cmd.Env = append(os.Environ(), "PAPER_SPRINT_FILTER="+mode)
				return cmd
			}
			if job, err := encode(t.Context(), child(tc.render), child(tc.filter)); err == nil || len(job) != 0 {
				t.Fatalf("unexpected success: %v", err)
			}
		})
	}
}
func TestMain(m *testing.M) {
	switch os.Getenv("PAPER_SPRINT_FILTER") {
	case "fail":
		fmt.Fprintln(os.Stderr, os.Getenv("PAPER_SPRINT_DIAGNOSTIC"))
		os.Exit(1)
	case "wait":
		if err := os.WriteFile(os.Getenv("PAPER_SPRINT_READY"), []byte("ready"), 0600); err != nil {
			os.Exit(2)
		}
		for {
			time.Sleep(time.Second)
		}
	case "ok":
		os.Exit(0)
	default:
		os.Exit(m.Run())
	}
}

func TestActiveCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	dir := t.TempDir()
	child := func(name string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0])
		cmd.Env = append(os.Environ(), "PAPER_SPRINT_FILTER=wait", "PAPER_SPRINT_READY="+filepath.Join(dir, name))
		return cmd
	}
	gs, driver := child("renderer"), child("driver")
	type result struct {
		job []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		job, err := encode(ctx, gs, driver)
		done <- result{job, err}
	}()
	deadline := time.After(10 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		_, a := os.Stat(filepath.Join(dir, "renderer"))
		_, b := os.Stat(filepath.Join(dir, "driver"))
		if a == nil && b == nil {
			break
		}
		select {
		case <-deadline:
			cancel()
			t.Fatal("children did not start")
		case r := <-done:
			t.Fatalf("conversion ended before cancellation: %v", r.err)
		case <-ticker.C:
		}
	}
	cancel()
	select {
	case r := <-done:
		if !errors.Is(r.err, context.Canceled) || len(r.job) != 0 {
			t.Fatalf("unexpected cancellation result: %v", r.err)
		}
		if gs.ProcessState == nil || driver.ProcessState == nil {
			t.Fatal("children were not reaped")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("conversion did not return after cancellation")
	}
}

func TestBothProcessErrors(t *testing.T) {
	child := func(detail string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), os.Args[0])
		cmd.Env = append(os.Environ(), "PAPER_SPRINT_FILTER=fail", "PAPER_SPRINT_DIAGNOSTIC="+detail)
		return cmd
	}
	job, err := encode(t.Context(), child("renderer diagnostic"), child("driver diagnostic"))
	if err == nil || len(job) != 0 {
		t.Fatalf("unexpected result: %v", err)
	}
	for _, detail := range []string{"Ghostscript", "brlaser", "renderer diagnostic", "driver diagnostic"} {
		if !strings.Contains(err.Error(), detail) {
			t.Errorf("missing %q in %v", detail, err)
		}
	}
}

func TestDiagnosticLimit(t *testing.T) {
	var log diagnosticBuffer
	p := bytes.Repeat([]byte("x"), diagnosticLimit+100)
	n, err := log.Write(p)
	if err != nil || n != len(p) || log.data.Len() != diagnosticLimit || !log.truncated {
		t.Fatal("diagnostic capture was not bounded")
	}
}
