// Package pipeline coordinates the stages of a Paper Sprint job.
package pipeline

import (
	"context"
	"io"

	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/pdf"
)

// Run reads a PDF and invokes both placeholder stages, returning the input size.
func Run(ctx context.Context, in io.Reader, log zerolog.Logger) (int, error) {
	data, err := pdf.Read(ctx, in)
	if err != nil {
		return 0, err
	}
	job, err := convert(ctx, log, data)
	if err != nil {
		return 0, err
	}
	if err = output(ctx, log, job); err != nil {
		return 0, err
	}
	return len(data), nil
}

// convert returns an empty job until the renderer is implemented.
func convert(ctx context.Context, log zerolog.Logger, _ []byte) ([]byte, error) {
	log.Debug().Msg("conversion stub")
	return nil, ctx.Err()
}

// output intentionally performs no I/O with the printer.
func output(ctx context.Context, log zerolog.Logger, _ []byte) error {
	log.Debug().Msg("output stub")
	return ctx.Err()
}
