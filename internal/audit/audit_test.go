// SPDX-License-Identifier: GPL-3.0-only

package audit

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nacht/internal/control"
)

func TestAuditAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local", "audit.jsonl")
	log := Log{Path: path}
	for _, status := range []string{"started", "completed"} {
		event := control.Event{Time: time.Now(), Operation: control.Restart, Target: "fixture.service", Result: status, Permission: "verified"}
		if err := log.Record(event); err != nil {
			t.Fatal(err)
		}
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	s := bufio.NewScanner(file)
	for _, want := range []string{"started", "completed"} {
		var event control.Event
		if !s.Scan() || json.Unmarshal(s.Bytes(), &event) != nil || event.Result != want || event.Target != "fixture.service" {
			t.Fatalf("audit record = %q", s.Text())
		}
	}
	if s.Scan() || s.Err() != nil {
		t.Fatalf("expected end of audit records: %v", s.Err())
	}
}
