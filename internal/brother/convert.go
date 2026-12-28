// Package brother renders PDFs for the Brother DCP-1610W.
package brother

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const defaultFilter = "/usr/lib/cups/filter/rastertobrlaser"

// Convert streams monochrome raster pages between two local processes.
// A job is returned only after both commands have exited successfully.
func Convert(ctx context.Context, data []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	filter := os.Getenv("BRLASER_FILTER")
	if filter == "" {
		filter = defaultFilter
	}
	// The A4 hardware margins in points follow brlaser.drv.
	gs := exec.CommandContext(ctx, "gs", "-q", "-dSAFER", "-dPDFSTOPONERROR",
		"-sDEVICE=cups", "-sPAPERSIZE=a4", "-dFIXEDMEDIA", "-dPDFFitPage",
		"-r600", "-dcupsBitsPerColor=1", "-dcupsColorSpace=3", "-sMediaType=PLAIN",
		"-o", "-", "-c", "<</.HWMargins [8 8 8 16]>>setpagedevice", "-f", "-")
	gs.Stdin = bytes.NewReader(data)
	// CUPS filter arguments: job ID, user, title, copies and options.
	driver := exec.CommandContext(ctx, filter, "1", "local", "PaperSprint", "1", "")
	return encode(ctx, gs, driver)
}

func encode(ctx context.Context, gs, driver *exec.Cmd) ([]byte, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	gs.Stdout = w
	driver.Stdin = r
	var job bytes.Buffer
	var renderLog, driverLog diagnosticBuffer
	gs.Stderr = &renderLog
	driver.Stderr = &driverLog
	driver.Stdout = &job
	// Close the parent copies promptly so failures propagate as EOF or broken pipe.
	err = driver.Start()
	_ = r.Close()
	if err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("start brlaser (install printer-driver-brlaser or set BRLASER_FILTER): %w", err)
	}
	renderErr := gs.Run()
	_ = w.Close()
	driverErr := driver.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if renderErr != nil {
		renderErr = processError("render PDF with Ghostscript (requires gs with the cups device)", renderErr, &renderLog)
	}
	if driverErr != nil {
		driverErr = processError("encode raster with brlaser", driverErr, &driverLog)
	}
	if err := errors.Join(renderErr, driverErr); err != nil {
		return nil, err
	}
	data := job.Bytes()
	if !bytes.Contains(data, []byte("@PJL JOB ")) || !bytes.Contains(data, []byte("@PJL ENTER LANGUAGE")) ||
		!bytes.Contains(data, []byte("@PJL EOJ")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("\x1b%-12345X")) {
		return nil, errors.New("brlaser produced an empty or incomplete print job")
	}
	return data, nil
}

const diagnosticLimit = 16 * 1024

type diagnosticBuffer struct {
	data      bytes.Buffer
	truncated bool
}

func (b *diagnosticBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if remaining := diagnosticLimit - b.data.Len(); n > remaining {
		p = p[:remaining]
		b.truncated = true
	}
	_, _ = b.data.Write(p)
	return n, nil
}

func processError(stage string, err error, log *diagnosticBuffer) error {
	detail := strings.TrimSpace(log.data.String())
	if log.truncated {
		detail += " [truncated]"
	}
	if detail == "" {
		return fmt.Errorf("%s: %w", stage, err)
	}
	return fmt.Errorf("%s: %w: %s", stage, err, detail)
}
