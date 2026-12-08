// SPDX-License-Identifier: GPL-3.0-only

package localfile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Locked serializes cooperating processes without leaving a stale lock after a crash.
func Locked(ctx context.Context, path string, update func() error) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ok, err := tryLock(file)
		if err != nil {
			return err
		}
		if ok {
			return update()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// Write publishes a complete file in the same directory as the destination.
func Write(path string, data []byte, replace bool) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".nacht-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	return publish(file.Name(), path, replace)
}
