// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"os/exec"
	"syscall"
)

func quietCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
