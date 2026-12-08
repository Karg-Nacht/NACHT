// SPDX-License-Identifier: GPL-3.0-only

package processes

import (
	"testing"
	"time"

	"nacht/internal/telemetry"
)

func TestFilterAndSortPreserveUnknownAndValidZero(t *testing.T) {
	at := time.Now()
	entries := []Entry{
		{PID: 20, Name: "demo B", CPU: telemetry.Missing[float64](at, "cpu", "%", "test", nil)},
		{PID: 10, Name: "DEMO A", Status: "running", CPU: telemetry.Reading(at, "cpu", "%", "test", 0.0)},
		{PID: 42, Name: "other", Status: "sleep", CPU: telemetry.Reading(at, "cpu", "%", "test", 90.0)},
	}
	result := Filter(entries, "dEmO", ByCPU, false)
	if len(result) != 2 || result[0].PID != 10 || result[1].PID != 20 || entries[0].PID != 20 {
		t.Fatalf("entries=%+v result=%+v", entries, result)
	}
	if result = Filter(entries, "", ByPID, true); len(result) != 1 || result[0].PID != 10 {
		t.Fatalf("running=%+v", result)
	}
}

func TestCPURejectsReusedPID(t *testing.T) {
	now := time.Now()
	entry := Entry{}
	updateCPU(&entry, sample{now.Add(-time.Hour), now, 10}, sample{now.Add(-time.Minute), now.Add(time.Second), 12})
	if entry.CPU.Value != nil {
		t.Fatal("CPU sample crossed two process identities")
	}
	updateCPU(&entry, sample{now, now, 10}, sample{now, now.Add(time.Second), 12})
	if entry.CPU.Value == nil || *entry.CPU.Value != 200 {
		t.Fatalf("CPU=%+v", entry.CPU)
	}
}
