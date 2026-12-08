// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"nacht/internal/report"
)

func TestWave02EventCLIAndHistory(t *testing.T) {
	isolatedProfile(t)
	run := func(args ...string) (int, []byte, string) {
		t.Helper()
		var out, diag bytes.Buffer
		code := Run(context.Background(), args, &out, &diag, "0.3.0-wave02")
		return code, out.Bytes(), diag.String()
	}
	for _, args := range [][]string{
		{"scan", "full", "--event-window", "quick", "--json"},
		{"scan", "full", "--event-window", "month", "--json", "--schema", "evidence-v1"},
		{"scan", "quick", "--event-window", "quick", "--json", "--schema", "evidence-v1"},
		{"scan", "checks", "--event-window", "quick"},
	} {
		if code, raw, diag := run(args...); code != 1 || len(raw) != 0 {
			t.Fatalf("invalid scope %v: exit %d, stdout=%d bytes, stderr=%q", args, code, len(raw), diag)
		}
	}
	code, raw, diag := run("scan", "custom", "--checks", "system.events,processes.resources,network.endpoints",
		"--event-window", "quick", "--json", "--schema", "evidence-v1")
	if code != 0 && code != 6 {
		t.Fatalf("scan exit %d: %s", code, diag)
	}
	var v report.EvidenceEnvelope
	if err := json.Unmarshal(raw, &v); err != nil || v.Windows == nil || v.Windows.Events == nil ||
		v.Windows.Events.Window.Profile != "quick" || v.Windows.Processes == nil || v.Windows.Network == nil {
		t.Fatalf("native scan has missing evidence: %v", err)
	}
	code, raw, diag = run("reports", "show", v.ID, "--json", "--schema", "evidence-v1")
	var restored report.EvidenceEnvelope
	if err := json.Unmarshal(raw, &restored); code != 0 || err != nil || !reflect.DeepEqual(restored.Windows, v.Windows) {
		t.Fatalf("stored evidence differs: exit %d, decode %v, stderr %s", code, err, diag)
	}
	code, raw, diag = run("reports", "show", v.ID, "--json")
	var legacy map[string]json.RawMessage
	if err := json.Unmarshal(raw, &legacy); code != 0 || err != nil || legacy["windows_intelligence"] != nil || legacy["schema"] != nil {
		t.Fatalf("legacy response gained extension fields: exit %d, decode %v, stderr %s", code, err, diag)
	}
}
