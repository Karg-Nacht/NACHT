// SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestWindows020SyntheticMissingSampleWire(t *testing.T) {
	raw, err := os.ReadFile("testdata/windows-020-synthetic-missing.json")
	if err != nil {
		t.Fatal(err)
	}
	var sample Sample
	if err := json.Unmarshal(raw, &sample); err != nil ||
		sample.Status != Restricted || sample.Value != nil {
		t.Fatalf("synthetic restricted fixture decoded as %+v, %v", sample, err)
	}
	sample.Missing = MissingReason(sample.Status, nil)
	projected, err := json.Marshal(sample)
	var old, current any
	if err != nil || json.Unmarshal(raw, &old) != nil || json.Unmarshal(projected, &current) != nil ||
		!reflect.DeepEqual(old, current) {
		t.Fatalf("legacy provider JSON changed: %s (%v)", projected, err)
	}
}
