// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func ProcessControlCapability(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fd, err := unix.PidfdOpen(os.Getpid(), 0)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) {
		return fmt.Errorf("%w: kernel process handles are unavailable", ErrUnsupported)
	}
	if err != nil {
		return linuxProcessError(err)
	}
	return unix.Close(fd)
}
