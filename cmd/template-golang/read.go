package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/rs/zerolog"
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
	data, err := readPDF(ctx, file)
	if err != nil {
		return err
	}
	job, err := convert(ctx, log, data)
	if err != nil {
		return err
	}
	if err = output(ctx, log, job); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Read %d bytes. Conversion and output are stubbed.\n", len(data))
	return err
}

func readPDF(ctx context.Context, in io.Reader) ([]byte, error) {
	var data bytes.Buffer
	buf := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := in.Read(buf)
		data.Write(buf[:n])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read input: %w", err)
		}
	}
	if !bytes.HasPrefix(data.Bytes(), []byte("%PDF-")) {
		return nil, errors.New("missing PDF header")
	}
	return data.Bytes(), nil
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
