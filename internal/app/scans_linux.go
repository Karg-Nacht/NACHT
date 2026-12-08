// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"nacht/internal/control"
	"nacht/internal/report"
	"nacht/internal/scan"
)

func (*App) Scans() (*scan.Engine, error) { return nil, control.ErrUnsupported }
func (*App) Reports() report.Store        { return report.Store{} }
func (*App) ScanAndStore(context.Context, scan.Request, func(scan.Progress)) (scan.Record, error) {
	return scan.Record{}, control.ErrUnsupported
}
