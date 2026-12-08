// SPDX-License-Identifier: GPL-3.0-only

package report

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestLegacyPartialHistoryFixture(t *testing.T) {
	src, err := os.ReadFile("testdata/windows-020-synthetic-partial.json")
	if err != nil {
		t.Fatal(err)
	}
	record, err := Decode(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	store := Store{State: t.TempDir(), Limit: 2}
	if _, err := store.Save(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(record.ID)
	if err != nil || !reflect.DeepEqual(record, loaded) {
		t.Fatalf("legacy round trip: %v", err)
	}
	var out bytes.Buffer
	if err := Render(&out, loaded, "json"); err != nil {
		t.Fatal(err)
	}
	var want, got any
	if json.Unmarshal(src, &want) != nil || json.Unmarshal(out.Bytes(), &got) != nil || !reflect.DeepEqual(want, got) {
		t.Fatalf("legacy report JSON changed: %s", &out)
	}
	out.Reset()
	if err := Print(&out, loaded, false); err != nil || !strings.Contains(out.String(), "UNAVAILABLE") {
		t.Fatalf("legacy text: %s (%v)", &out, err)
	}
	if diff := Compare(record, loaded); len(diff.Checks) != 0 {
		t.Fatalf("legacy compare: %+v", diff)
	}
}
