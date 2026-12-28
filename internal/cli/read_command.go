package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/pipeline"
)

type readCmd struct {
	File string `arg:"" help:"PDF file to read."`
}

func (cmd readCmd) execute(ctx context.Context, log zerolog.Logger, out io.Writer) error {
	file, err := os.Open(cmd.File)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer func() { _ = file.Close() }()
	size, err := pipeline.Run(ctx, file, log)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Read %d bytes. Conversion and output are stubbed.\n", size)
	return err
}
