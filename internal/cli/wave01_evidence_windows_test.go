// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"nacht/internal/evidence"
	"nacht/internal/report"
)

func TestEvidenceOptInAndStoredProjection(t *testing.T) {
	configPath := isolatedProfile(t)
	run := func(want int, arguments ...string) []byte {
		t.Helper()
		var out, diag bytes.Buffer
		if code := Run(context.Background(), arguments, &out, &diag, "0.2.0"); code != want {
			t.Fatalf("%v: exit %d, want %d, stderr %q", arguments, code, want, diag.String())
		}
		return out.Bytes()
	}
	for _, args := range [][]string{
		{"scan", "quick", "--schema", "evidence-v1"}, {"scan", "quick", "--json", "--schema", "v2"},
		{"scan", "quick", "--json", "--plan", "--schema", "evidence-v1"}, {"scan", "checks", "--json", "--schema", "evidence-v1"},
		{"reports", "list", "--json", "--schema", "evidence-v1"}, {"reports", "show", "bad", "--schema", "evidence-v1"},
	} {
		if out := run(1, args...); len(out) != 0 {
			t.Fatalf("invalid options emitted stdout: %s", out)
		}
	}
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("invalid evidence flags reached configuration bootstrap: %v", err)
	}
	var v report.EvidenceEnvelope
	raw := run(0, "scan", "custom", "--checks", "system.host", "--json", "--schema", "evidence-v1")
	if err := json.Unmarshal(raw, &v); err != nil || v.Coverage == nil || v.State != "complete" || v.Coverage.Checks.Observed != 1 {
		t.Fatalf("unexpected evidence payload: %v, state=%q", err, v.State)
	}
	for _, args := range [][]string{
		{"reports", "show", v.ID, "--json", "--schema", "evidence-v1"},
		{"reports", "show", v.ID, "--json"},
	} {
		raw := run(0, args...)
		var got any
		var want []byte
		if len(args) == 4 {
			want, _ = json.Marshal(v.Record)
		} else {
			want, _ = json.Marshal(v)
		}
		var expected any
		if json.Unmarshal(raw, &got) != nil || json.Unmarshal(want, &expected) != nil || !reflect.DeepEqual(got, expected) {
			t.Fatalf("stored document differs for %v", args[:2])
		}
	}
}

func TestEvidenceScopesIncludeMissingNativeSources(t *testing.T) {
	isolatedProfile(t)
	for _, profile := range []string{"quick", "network"} {
		var out, diag bytes.Buffer
		code := Run(context.Background(), []string{"scan", profile, "--json", "--schema", "evidence-v1"}, &out, &diag, "0.2.0")
		if code != 0 && code != 6 && code != 7 {
			t.Fatalf("%s exit %d: %s", profile, code, diag.String())
		}
		var v report.EvidenceEnvelope
		if err := json.Unmarshal(out.Bytes(), &v); err != nil || v.Coverage == nil || v.Coverage.Checks.Expected != len(v.Record.Checks) {
			t.Fatalf("%s: coverage absent or check scope mismatch (%v)", profile, err)
		}
		families := map[string]bool{}
		for _, o := range v.Observations {
			if o.State == evidence.Missing && (!o.Reason.Valid() || o.Value != nil) {
				t.Fatalf("missing field has a fabricated value or no reason: %+v", o.Field)
			}
			if o.Field.ID == "endpoint_rows" {
				families[o.Scope] = true
			}
		}
		if profile == "network" {
			for _, scope := range []string{"tcp4", "tcp6", "udp4", "udp6"} {
				if !families[scope] {
					t.Fatalf("scope lost %s", scope)
				}
			}
		} else if v.Coverage.Fields.Expected < 2 || len(v.Attempts) == 0 {
			t.Fatal("Quick evidence did not include registry fields and attempts")
		}
	}
}
