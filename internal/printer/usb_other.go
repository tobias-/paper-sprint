//go:build !linux

package printer

import (
	"context"
	"errors"
)

// SendUSB requires the Linux usblp driver.
func SendUSB(context.Context, string, []byte) error {
	return errors.New("USB printing requires Linux with the usblp driver")
}
