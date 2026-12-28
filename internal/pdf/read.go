// Package pdf reads local PDF data without rendering it.
package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
)

// Read reads the input and checks its PDF header. It does not validate the document.
func Read(ctx context.Context, in io.Reader) ([]byte, error) {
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
