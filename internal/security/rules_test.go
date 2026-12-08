// SPDX-License-Identifier: GPL-3.0-only

package security

import (
	"reflect"
	"testing"
	"time"
)

func TestRuleFixtures(t *testing.T) {
	yes, no := true, false
	now := time.Unix(100, 0).UTC()
	signed := File{Exists: &yes, Signature: "valid", Publisher: "Test publisher"}
	unsigned := File{Exists: &yes, Signature: "unsigned", UserLocation: true}
	temp := File{Exists: &yes, Signature: "unsigned", Temporary: true, UserLocation: true}
	missing := File{Exists: &no}
	unavailable := File{Signature: "unavailable"}
	mismatch := File{Exists: &yes, Signature: "digest_mismatch"}
	for _, fixture := range []struct {
		name, source, kind string
		file               *File
		enabled            *bool
		listener           bool
		findings           int
	}{
		{"signed executable", "process table", "process", &signed, nil, false, 0},
		{"unsigned internal utility", "process table", "process", &unsigned, nil, false, 0},
		{"legitimate per-user app", "Task Scheduler", "startup", &unsigned, &yes, false, 0},
		{"temporary executable", "process table", "process", &temp, nil, false, 1},
		{"temporary listener", "process table", "process", &temp, nil, true, 2},
		{"missing executable", "Registry Run", "startup", &missing, &yes, false, 1},
		{"disabled missing task", "Task Scheduler", "startup", &missing, &no, false, 0},
		{"unusual enabled task", "Task Scheduler", "startup", &temp, &yes, false, 1},
		{"unusual service", "Win32_Service", "startup", &mismatch, &yes, false, 1},
		{"unknown certificate", "Win32_SystemDriver", "driver", &unavailable, nil, false, 0},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			o := Object{ID: "test-identity", Name: fixture.name, Source: fixture.source, Category: fixture.kind,
				File: fixture.file, Enabled: fixture.enabled, Listener: fixture.listener}
			findings := Evaluate([]Object{o, o}, now)
			if len(findings) != fixture.findings || !reflect.DeepEqual(findings, Evaluate([]Object{o}, now)) {
				t.Fatalf("%+v", findings)
			}
			for _, f := range findings {
				if len(f.Fingerprint) != 64 || f.Severity == "" || f.Confidence == "" || f.Severity == "critical" ||
					len(f.Evidence) == 0 || f.Evidence[0].ObservedAt != now {
					t.Fatalf("bad finding: %+v", f)
				}
			}
		})
	}
}
