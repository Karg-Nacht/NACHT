// SPDX-License-Identifier: GPL-3.0-only

package processes

import (
	"context"

	"github.com/shirou/gopsutil/v4/process"
)

func platformProcessIDs(ctx context.Context) ([]processID, error) {
	pids, err := process.PidsWithContext(ctx)
	result := make([]processID, 0, len(pids))
	for _, pid := range pids {
		result = append(result, processID{pid: pid})
	}
	return result, err
}
