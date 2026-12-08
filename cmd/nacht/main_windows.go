// SPDX-License-Identifier: GPL-3.0-only

package main

import "github.com/spf13/cobra"

func init() {
	// NACHT opens its dashboard in the console allocated by Explorer.
	cobra.MousetrapHelpText = ""
}
