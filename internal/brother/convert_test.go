package brother

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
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
		os.Exit(1)
	case "ok":
		os.Exit(0)
	default:
		os.Exit(m.Run())
	}
}
