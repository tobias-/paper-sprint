// Package pipeline coordinates the stages of a Paper Sprint job.
package pipeline

import (
	"context"
	"io"

	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/brother"
	"github.com/tobias-/paper-sprint/internal/pdf"
)

// Run reads and converts one document, returning the complete printer-ready job.
func Run(ctx context.Context, in io.Reader, log zerolog.Logger) ([]byte, error) {
	return run(ctx, in, log, brother.Convert)
}

func run(ctx context.Context, in io.Reader, log zerolog.Logger, convert func(context.Context, []byte) ([]byte, error)) ([]byte, error) {
	data, err := pdf.Read(ctx, in)
	if err != nil {
		return nil, err
	}
	log.Debug().Msg("converting PDF")
	job, err := convert(ctx, data)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	log.Debug().Int("bytes", len(job)).Msg("converted PDF")
	return job, nil
}
