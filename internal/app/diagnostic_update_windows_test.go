// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"nacht/internal/evidence"
	"testing"
)

func TestUpdateHistoryChronologyKeepsRevisionAndOperationSeparate(t *testing.T) {
	id := updateGUID("98c23dfa-974a-4b3b-bfb7-d8bedb2e68fd")
	if id == "" {
		t.Fatal("unbraced WUA update ID was rejected")
	}
	row := func(key, revision, operation, result string) evidence.DiagnosticRow {
		item := factRow(key)
		fact(item, "update_id", id)
		fact(item, "revision", revision)
		fact(item, "operation", operation)
		fact(item, "result_code", result)
		fact(item, "occurred_at", "2026-12-05T00:00:00Z")
		return item
	}
	rows := []evidence.DiagnosticRow{
		row("failed", "1", "1", "4"),
		row("other-revision", "2", "1", "2"),
		row("retried", "1", "1", "2"),
		row("uninstall", "1", "2", "2"),
	}
	linkUpdateHistory(rows)
	if rows[2].Values["previous_operation"] != "failed" || rows[2].Values["previous_result_code"] != "4" ||
		rows[1].Values["previous_operation"] != "" || rows[3].Values["previous_operation"] != "" {
		t.Fatalf("Unexpected chronology: %+v", rows)
	}
}
