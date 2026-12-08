// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestExplorerLaunchIsEnabled(t *testing.T) {
	if cobra.MousetrapHelpText != "" {
		t.Fatal("Cobra must allow Explorer to open the NACHT dashboard")
	}
}
