package printer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// SendUSB sends one complete job to a Linux usblp character device.
func SendUSB(ctx context.Context, device string, job []byte) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	fd, err := unix.Open(device, unix.O_WRONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NOCTTY|unix.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open USB printer (check the device, usblp driver and write access): %w", err)
	}
	err = verifyUSBPrinter(fd)
	if err == nil {
		err = writeUSB(ctx, fd, job)
	}
	closeErr := unix.Close(fd)
	if err != nil {
		return err
	}
	if closeErr != nil {
		return fmt.Errorf("close USB printer: %w", closeErr)
	}
	return nil
}

// Check the opened descriptor. USB minors are dynamically allocated and can
// also belong to other device classes.
func verifyUSBPrinter(fd int) error {
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect USB printer: %w", err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFCHR {
		return errors.New("USB printer must be a character device")
	}
	driver := fmt.Sprintf("/sys/dev/char/%d:%d/device/driver", unix.Major(stat.Rdev), unix.Minor(stat.Rdev))
	target, err := os.Readlink(driver)
	if err != nil || filepath.Base(target) != "usblp" {
		return errors.New("cannot verify USB printer driver (requires usblp and mounted sysfs)")
	}
	return nil
}

func writeUSB(ctx context.Context, fd int, job []byte) error {
	written := 0
	for {
		// In nonblocking mode usblp can report bytes before the USB transfer
		// completes. Wait for POLLOUT after the last write too, or close can
		// discard the final transfer.
		if err := waitWritable(ctx, fd); err != nil {
			return fmt.Errorf("wait for USB printer (%d of %d bytes written): %w", written, len(job), err)
		}
		if written == len(job) {
			return nil
		}
		n, err := unix.Write(fd, job[written:])
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EINTR) {
			continue
		}
		if err == nil && n == 0 {
			err = io.ErrNoProgress
		}
		if err != nil {
			return fmt.Errorf("send USB print job (%d of %d bytes written): %w", written, len(job), err)
		}
		written += n
	}
}

func waitWritable(ctx context.Context, fd int) error {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLOUT}}
	for ctx.Err() == nil {
		// Bound cancellation latency without a goroutine racing Close on fd.
		n, err := unix.Poll(fds, 50)
		if errors.Is(err, unix.EINTR) || (err == nil && n == 0) {
			continue
		}
		if err != nil {
			return err
		}
		if fds[0].Revents&(unix.POLLHUP|unix.POLLERR|unix.POLLNVAL) != 0 {
			return errors.New("USB printer disconnected or unavailable")
		}
		if fds[0].Revents&unix.POLLOUT != 0 {
			break
		}
	}
	return ctx.Err()
}
