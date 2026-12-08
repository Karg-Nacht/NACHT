// SPDX-License-Identifier: GPL-3.0-only

// Package localexec captures bounded output from fixed, local utility calls.
package localexec

import (
	"bytes"
	"errors"
	"os/exec"
	"time"
)

type capture struct {
	buffer   bytes.Buffer
	limit    int
	exceeded bool
}

func (c *capture) Write(p []byte) (int, error) {
	remaining := c.limit - c.buffer.Len()
	if len(p) > remaining {
		c.exceeded = true
	}
	_, _ = c.buffer.Write(p[:min(len(p), remaining)])
	return len(p), nil
}

func Output(cmd *exec.Cmd, limit int) ([]byte, []byte, error) {
	out, stderr := &capture{limit: limit}, &capture{limit: 2048}
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = out, stderr, 200*time.Millisecond
	err := cmd.Run()
	if out.exceeded {
		err = errors.Join(err, errors.New("local utility output exceeded its limit"))
	}
	return out.buffer.Bytes(), stderr.buffer.Bytes(), err
}
