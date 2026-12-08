// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNvidiaIndividualMetricAvailability(t *testing.T) {
	at := time.Unix(11, 0)
	raw := "GPU-A, \"NVIDIA test, model\", 1.0, 0, 8192, 0, 8192, N/A, [Not Supported], 4.5, 210, 405\n" +
		"GPU-B, Model B, 1.0, 36, 2048, 1024, 1024, 38, 22, NaN, 900, 600\n"
	values, err := parseNvidia(at, strings.NewReader(raw))
	if err != nil || len(values) != 2 {
		t.Fatalf("values=%+v err=%v", values, err)
	}
	a, b := values[0], values[1]
	if a.Model != "NVIDIA test, model" || a.Usage.Value == nil || *a.Usage.Value != 0 ||
		a.Fan.Value != nil || a.Temperature.Status != Unavailable || *a.VRAMTotal.Value != uint64(8)<<30 ||
		a.Usage.CollectedAt != at || b.Power.Value != nil || *b.Temperature.Value != 38 {
		t.Fatalf("unexpected values: %+v", values)
	}
}

func TestNvidiaPartialParse(t *testing.T) {
	got, err := parseNvidia(time.Now(), strings.NewReader("broken,row\nGPU-B, M, D, 36, 100, 25, 75, 38, 22, 8, 900, 600\n"))
	if len(got) != 1 || err == nil || got[0].ID != "GPU-B" {
		t.Fatalf("values=%+v err=%v", got, err)
	}
}

func TestMetricJSONKeepsZeroAndExactBytes(t *testing.T) {
	at := time.Unix(0, 0).UTC()
	input := []Bytes{Reading(at, "zero", "bytes", "test", uint64(0)),
		Missing[uint64](at, "disabled", "bytes", "test", ErrDisabled),
		Reading(at, "large", "bytes", "test", uint64(9007199254740993))}
	raw, err := json.Marshal(input)
	if err != nil || !strings.Contains(string(raw), `"value":null`) || !strings.Contains(string(raw), `"status":"disabled"`) ||
		!strings.Contains(string(raw), `"value":9007199254740993`) {
		t.Fatalf("JSON=%s err=%v", raw, err)
	}
	var result []Bytes
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if result[0].Value == nil || *result[0].Value != 0 || result[1].Value != nil || *result[2].Value != *input[2].Value {
		t.Fatalf("unexpected values: %+v", result)
	}
}
