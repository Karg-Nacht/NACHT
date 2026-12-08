// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"

	"nacht/internal/evidence"
)

func (a *App) HardwareDatasets(context.Context, bool) ([]evidence.DiagnosticDataset, error) {
	return nil, evidence.Unsupported
}
