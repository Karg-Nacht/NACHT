// SPDX-License-Identifier: GPL-3.0-only

package scan

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"nacht/internal/evidence"
)

func TestCutoffFreezesPublishedResult(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	slow := sampleCheck("stalled", func(ctx context.Context, _ Input) Result {
		Publish(ctx, Result{Status: Info, Summary: "synthetic partial", Data: []int{9}})
		close(entered)
		<-release
		Publish(ctx, Result{Status: Pass, Data: []int{10}})
		return Result{Status: Pass, Data: []int{11}}
	})
	fast := sampleCheck("quick", func(context.Context, Input) Result { return Result{Status: Pass} })
	engine, err := New("test", 2, []Check{slow, fast})
	if err != nil {
		t.Fatal(err)
	}
	record, err := engine.Run(ctx, Request{Profile: Quick, Input: Input{Extended: true}}, func(p Progress) {
		if p.Phase == "CHECK_COMPLETED" && p.CheckID == "quick" {
			<-entered
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || record.Status != "PARTIAL" || record.Checks[1].Status != Pass {
		t.Fatalf("cutoff: %+v, %v", record, err)
	}
	if result := record.Checks[0]; result.Missing != evidence.Canceled || !reflect.DeepEqual(result.Data, []int{9}) {
		t.Fatalf("checkpoint lost: %+v", result)
	}
}
