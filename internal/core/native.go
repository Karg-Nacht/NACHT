// SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"context"
	"sync"
	"time"

	"nacht/internal/evidence"
)

type NativeFamily uint8

const (
	NativeWMI NativeFamily = iota
	NativeAutomation
	NativeTrust
	NativeServiceTrust
	NativeEventSummary
	NativePackageMetadata
	nativeFamilyCount
)

type NativeTiming struct {
	Family          NativeFamily
	Wait, Execution time.Duration
}

type nativeTimingKey struct{}

// WithNativeTimings observes completed native operations for diagnostics.
// The observer can run on multiple workers and must return promptly.
func WithNativeTimings(ctx context.Context, observe func(NativeTiming)) context.Context {
	return context.WithValue(ctx, nativeTimingKey{}, observe)
}

type nativeLane struct {
	turn    chan struct{}
	waiters chan struct{}
	mu      sync.Mutex
	active  <-chan struct{}
	blocked bool
}

func newNativeLane() *nativeLane {
	return &nativeLane{turn: make(chan struct{}, 1), waiters: make(chan struct{}, 8)}
}

// RunNative admits one real native call per family, from the Registry's
// shared worker budget. Caller cutoff cannot free a native thread or COM object.
func RunNative[T any](ctx context.Context, r *Registry, family NativeFamily, budget time.Duration, collect func(context.Context) (T, error)) (T, error) {
	var zero T
	queued := time.Now()
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if family >= nativeFamilyCount || r.native[family] == nil {
		return zero, evidence.Unsupported
	}
	lane := r.native[family]
	lane.mu.Lock()
	blocked := lane.blocked
	lane.mu.Unlock()
	if blocked {
		return zero, evidence.Timeout
	}
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	queueError := func() error {
		if err := parent.Err(); err != nil {
			return err
		}
		return evidence.Budget
	}
	select {
	case lane.waiters <- struct{}{}:
	default:
		return zero, evidence.Budget
	}
	select {
	case lane.turn <- struct{}{}:
		<-lane.waiters
	case <-ctx.Done():
		<-lane.waiters
		return zero, queueError()
	}
	select {
	case r.workers <- struct{}{}:
	case <-ctx.Done():
		<-lane.turn
		return zero, queueError()
	}
	if ctx.Err() != nil {
		<-r.workers
		<-lane.turn
		return zero, queueError()
	}
	done := make(chan struct{})
	lane.mu.Lock()
	lane.active = done
	lane.mu.Unlock()
	var value T
	var err error
	go func() {
		defer func() {
			if recover() != nil {
				err = evidence.Transient
			}
			lane.mu.Lock()
			lane.active, lane.blocked = nil, false
			<-r.workers
			<-lane.turn
			close(done)
			lane.mu.Unlock()
		}()
		started := time.Now()
		value, err = collect(ctx)
		if observe, ok := ctx.Value(nativeTimingKey{}).(func(NativeTiming)); ok {
			observe(NativeTiming{Family: family, Wait: started.Sub(queued), Execution: time.Since(started)})
		}
	}()
	select {
	case <-done:
		return value, err
	case <-ctx.Done():
		lane.mu.Lock()
		if lane.active == done {
			lane.blocked = true
		}
		lane.mu.Unlock()
		select {
		case <-done:
			return value, err
		default:
			return zero, ctx.Err()
		}
	}
}
