// SPDX-License-Identifier: GPL-3.0-only

package tui

import "golang.org/x/sys/windows"

func nativeUnicode() bool {
	cp, err := windows.GetConsoleOutputCP()
	return err == nil && cp == 65001
}
