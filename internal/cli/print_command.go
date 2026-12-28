package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/printer"
)

type printCmd struct {
	PDF  pdfCmd `embed:""`
	Host string `required:"" placeholder:"HOST" help:"Printer hostname or IP address, without a port."`
	Port string `default:"9100" placeholder:"PORT" help:"Raw TCP port (1-65535, default ${default})."`
}

func validPrinterHost(host string) bool {
	if host == "" || strings.ContainsAny(host, " \t\r\n/@?#[]\\") {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		// Unspecified addresses can accidentally route the job to this computer.
		return !ip.Unmap().WithZone("").IsUnspecified()
	}
	// Leave name resolution to the dialer, but reject host:port and URLs.
	return !strings.ContainsAny(host, ":%=")
}

func (cmd printCmd) Validate() error {
	if !validPrinterHost(cmd.Host) {
		return errors.New("--host must be a printer hostname or IP address without a port")
	}
	if port, err := strconv.ParseUint(cmd.Port, 10, 16); err != nil || port == 0 {
		return errors.New("--port must be a number from 1 to 65535")
	}
	return nil
}

func (cmd printCmd) address() string {
	return net.JoinHostPort(cmd.Host, cmd.Port)
}

func (cmd printCmd) print(ctx context.Context, log zerolog.Logger, out io.Writer) error {
	job, err := cmd.PDF.job(ctx, log)
	if err != nil {
		return err
	}
	log.Debug().Int("bytes", len(job)).Msg("sending print job")
	if err := printer.Send(ctx, cmd.address(), job); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Sent %d bytes to printer.\n", len(job))
	return err
}
