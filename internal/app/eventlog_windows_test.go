// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

type fixtureEventQuery struct {
	openErr, nextErr, renderErr, closeErr error
	rows, malformed, cursor               int
	hasFailedResult                       bool
	closed                                []uintptr
	canceling, canceled                   chan struct{}
}

func (q *fixtureEventQuery) open(*uint16, string) (uintptr, error) {
	if q.openErr != nil {
		return 0, q.openErr
	}
	return 1, nil
}

func (q *fixtureEventQuery) next(uintptr) (uintptr, error) {
	q.cursor++
	if q.canceling != nil && q.cursor > q.rows {
		close(q.canceling)
		<-q.canceled
		return 0, windows.ERROR_CANCELLED
	}
	if q.cursor <= q.rows {
		return uintptr(q.cursor + 1), nil
	}
	if q.hasFailedResult {
		return uintptr(q.cursor + 1), q.nextErr
	}
	if q.nextErr != nil {
		return 0, q.nextErr
	}
	return 0, windows.ERROR_NO_MORE_ITEMS
}

func (q *fixtureEventQuery) render(h uintptr) (string, error) {
	if q.cursor == q.malformed {
		return "<Event", nil
	}
	return fmt.Sprint(h), q.renderErr
}

func (q *fixtureEventQuery) close(h uintptr) error {
	q.closed = append(q.closed, h)
	if h == 1 {
		return q.closeErr
	}
	return nil
}

func (q *fixtureEventQuery) cancel(uintptr) { close(q.canceled) }

func TestWave041EventQueryOutcomes(t *testing.T) {
	for _, tt := range []struct {
		name                string
		query               fixtureEventQuery
		limit, rows, bad    int
		reason              evidence.Reason
		complete, truncated bool
		code                uint32
	}{
		{name: "normal", query: fixtureEventQuery{rows: 2}, limit: 3, rows: 2, complete: true},
		{name: "empty", limit: 3, complete: true},
		{name: "large truncated", query: fixtureEventQuery{rows: 130}, limit: 128, rows: 128, truncated: true, reason: evidence.Budget},
		{name: "malformed XML preserves valid rows", query: fixtureEventQuery{rows: 3, malformed: 2}, limit: 4, rows: 2, bad: 1, reason: evidence.Malformed},
		{name: "permission denied", query: fixtureEventQuery{openErr: windows.ERROR_ACCESS_DENIED}, limit: 4, reason: evidence.Restricted, code: 5},
		{name: "provider next failed", query: fixtureEventQuery{rows: 4, nextErr: windows.ERROR_INVALID_HANDLE, hasFailedResult: true}, limit: 5, rows: 4, reason: evidence.Transient, code: 6},
		{name: "provider render failed", query: fixtureEventQuery{rows: 1, renderErr: windows.ERROR_ACCESS_DENIED}, limit: 4, reason: evidence.Restricted, code: 5},
		{name: "provider close failed", query: fixtureEventQuery{rows: 1, closeErr: windows.ERROR_INVALID_HANDLE}, limit: 4, rows: 1, reason: evidence.Transient, code: 6},
	} {
		t.Run(tt.name, func(t *testing.T) {
			st, checkpoints := runFixtureEventQuery(context.Background(), &tt.query, tt.limit)
			if st.Count != tt.rows || st.Malformed != tt.bad || st.Reason != tt.reason || st.Complete != tt.complete || st.Truncated != tt.truncated {
				t.Fatalf("outcome = %+v", st)
			}
			if tt.code != 0 && (st.Native == nil || st.Native.Code != tt.code) {
				t.Fatalf("native code = %+v", st.Native)
			}
			if tt.reason == evidence.Restricted && (st.Accessible == nil || *st.Accessible) {
				t.Fatalf("denial lost: %+v", st)
			}
			var want []uintptr
			if tt.query.openErr == nil {
				owned := min(tt.query.rows, tt.limit+1)
				if tt.query.renderErr != nil {
					owned = 1
				}
				if tt.query.hasFailedResult {
					owned++
				}
				for i := 0; i < owned; i++ {
					want = append(want, uintptr(i+2))
				}
				want = append(want, 1)
			}
			if !reflect.DeepEqual(tt.query.closed, want) || checkpoints != tt.rows/8 {
				t.Fatalf("close calls = %v, want %v; checkpoints = %d", tt.query.closed, want, checkpoints)
			}
		})
	}
}

func TestWave041EventQueryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := fixtureEventQuery{rows: 8, canceling: make(chan struct{}), canceled: make(chan struct{})}
	go func() {
		<-q.canceling
		cancel()
	}()
	st, checkpoints := runFixtureEventQuery(ctx, &q, 9)
	if st.Reason != evidence.Canceled || st.Count != 8 || st.Complete || checkpoints != 1 || len(q.closed) != 9 || q.closed[8] != 1 {
		t.Fatalf("canceled query lost records or ownership: %+v, checkpoints %d, closed %v", st, checkpoints, q.closed)
	}
}

func runFixtureEventQuery(ctx context.Context, q *fixtureEventQuery, limit int) (evidence.EventChannel, int) {
	at := time.Now().UTC()
	window := evidence.EventWindow{Start: at.Add(-time.Hour), End: at.Add(time.Hour)}
	st := evidence.EventChannel{Channel: "System", Limit: limit}
	checkpoints := 0
	readEventQuery(ctx, q, nil, window, &st, "", "*", func(raw, _, _ string, _ time.Time) (evidence.EventRecord, error) {
		if raw == "<Event" {
			return evidence.EventRecord{}, errors.New("malformed fixture")
		}
		return evidence.EventRecord{Created: at, Identity: raw}, nil
	}, func(evidence.EventRecord) { st.Count++ }, func() { checkpoints++ })
	return st, checkpoints
}

func TestWave041NativeEventQueriesConcurrent(t *testing.T) {
	for i := 0; i < 4; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			name := windows.StringToUTF16Ptr("System")
			at := time.Now().UTC()
			window := evidence.EventWindow{Start: at.Add(-7 * 24 * time.Hour), End: at}
			for j := 0; j < 8; j++ {
				st := evidence.EventChannel{Channel: "System", Limit: 1}
				queryEventScope(ctx, name, window, &st, "", "*[System[EventID=0 and EventID=1]]", normalizeEvent,
					func(evidence.EventRecord) { st.Count++ }, func() {})
				if !st.Queried || !st.Complete || st.Count != 0 || st.Reason != "" {
					t.Fatalf("successful empty native query: %+v", st)
				}
				st = evidence.EventChannel{Channel: "System", Limit: 1}
				queryEvents(ctx, name, window, &st, "", func(evidence.EventRecord) { st.Count++ }, func() {})
				if !st.Queried || st.Count != 1 || !st.Complete && !st.Truncated {
					t.Fatalf("native query with records: %+v", st)
				}
			}
		})
	}
}
