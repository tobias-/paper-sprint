package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/pdf"
	"github.com/tobias-/paper-sprint/internal/pipeline"
)

type pdfCmd struct {
	File string `arg:"" help:"PDF file to read."`
}

func (cmd pdfCmd) convert(ctx context.Context, log zerolog.Logger, out io.Writer) error {
	file, err := os.Open(cmd.File)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer func() { _ = file.Close() }()
	size, err := pipeline.Run(ctx, file, log)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Converted to %d bytes. Printer output is stubbed.\n", size)
	return err
}

func (cmd pdfCmd) read(ctx context.Context, out io.Writer) error {
	file, err := os.Open(cmd.File)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer func() { _ = file.Close() }()
	data, err := pdf.Read(ctx, file)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Read %d bytes.\n", len(data))
	return err
}
