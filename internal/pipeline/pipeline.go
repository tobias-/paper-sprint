// Package pipeline coordinates the stages of a Paper Sprint job.
package pipeline

import (
	"context"
	"io"

	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/brother"
	"github.com/tobias-/paper-sprint/internal/pdf"
	"github.com/tobias-/paper-sprint/internal/printer"
)

// Run reads and converts one document, returning the encoded byte count.
func Run(ctx context.Context, in io.Reader, log zerolog.Logger) (int, error) {
	return run(ctx, in, log, brother.Convert)
}

func run(ctx context.Context, in io.Reader, log zerolog.Logger, convert func(context.Context, []byte) ([]byte, error)) (int, error) {
	data, err := pdf.Read(ctx, in)
	if err != nil {
		return 0, err
	}
	log.Debug().Msg("converting PDF")
	job, err := convert(ctx, data)
	if err != nil {
		return 0, err
	}
	if err = output(ctx, log, job); err != nil {
		return 0, err
	}
	return len(job), nil
}

// output intentionally performs no I/O with the printer.
func output(ctx context.Context, log zerolog.Logger, job []byte) error {
	log.Debug().Int("bytes", len(job)).Msg("output stub")
	return ctx.Err()
}

// Print converts a PDF and sends the resulting job to a network printer.
func Print(ctx context.Context, in io.Reader, log zerolog.Logger, host, port string) (int, error) {
	data, err := pdf.Read(ctx, in)
	if err != nil {
		return 0, err
	}
	log.Debug().Msg("converting PDF")
	job, err := brother.Convert(ctx, data)
	if err != nil {
		return 0, err
	}
	if err := printer.Send(ctx, host, port, job); err != nil {
		return 0, err
	}
	return len(job), nil
}
