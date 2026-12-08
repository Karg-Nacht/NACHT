// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"slices"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
)

// HardwareDatasets reuses the same attempts as evidence scans. The caller
// chooses a view refresh cadence, while Registry owns work and cancellation.
func (a *App) HardwareDatasets(ctx context.Context, inventory bool) ([]evidence.DiagnosticDataset, error) {
	if err := a.registerWaveProviders(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	ids := []string{"PV14", "PV07", "PV15-nvml"}
	if inventory {
		ids = []string{"PV13", "PV17", "PV10", "PV05-failures"}
	}
	var sources []diagnosticSource
	for _, source := range diagnosticSources {
		if slices.Contains(ids, source.id) {
			sources = append(sources, source)
		}
	}
	var result scan.Result
	a.collectDiagnostics(ctx, &result, sources)
	return result.Intelligence.Diagnostics, ctx.Err()
}
