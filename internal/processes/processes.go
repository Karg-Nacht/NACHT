// SPDX-License-Identifier: GPL-3.0-only

package processes

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"
	"nacht/internal/telemetry"
)

type Entry struct {
	PID     int32            `json:"pid"`
	Name    string           `json:"name"`
	CPU     telemetry.Number `json:"cpu"`
	Memory  telemetry.Bytes  `json:"memory"`
	Status  string           `json:"status"`
	Owner   string           `json:"owner"`
	Started *time.Time       `json:"start_time"`
}

type Detail struct {
	ExecutableError error `json:"-"`
	Entry
	Executable string `json:"executable"`
	ParentPID  *int32 `json:"parent_pid"`
	Threads    *int32 `json:"threads"`
}

type sample struct {
	start time.Time
	at    time.Time
	cpu   float64
}

type Collector struct {
	mu       sync.Mutex
	previous map[int32]sample
}

type processID struct {
	pid  int32
	name string
}

func snapshot(ctx context.Context, p *process.Process, withOwner bool) Entry {
	at := time.Now()
	name, _ := p.NameWithContext(ctx)
	status, _ := p.StatusWithContext(ctx)
	if strings.TrimSpace(strings.Join(status, "")) == "" {
		if alive, err := p.IsRunningWithContext(ctx); err == nil && alive {
			status = []string{"active"}
		}
	}
	entry := Entry{PID: p.Pid, Name: name, Status: strings.Join(status, ", ")}
	if withOwner {
		entry.Owner, _ = p.UsernameWithContext(ctx)
	}
	if created, err := p.CreateTimeWithContext(ctx); err == nil && created > 0 {
		t := time.UnixMilli(created)
		entry.Started = &t
	}
	entry.CPU = telemetry.Missing[float64](at, "process.cpu", "%", "gopsutil", nil)
	if memory, err := p.MemoryInfoWithContext(ctx); err == nil {
		entry.Memory = telemetry.Reading(at, "process.rss", "bytes", "gopsutil", memory.RSS)
	} else {
		entry.Memory = telemetry.Missing[uint64](at, "process.rss", "bytes", "gopsutil", err)
	}
	return entry
}

func counters(ctx context.Context, p *process.Process, start *time.Time) (sample, bool) {
	if start == nil {
		return sample{}, false
	}
	value, err := p.TimesWithContext(ctx)
	if err != nil {
		return sample{}, false
	}
	return sample{*start, time.Now(), value.User + value.System}, true
}

func updateCPU(entry *Entry, old, sample sample) {
	elapsed := sample.at.Sub(old.at).Seconds()
	if sample.start.Equal(old.start) && elapsed > 0 && sample.cpu >= old.cpu {
		entry.CPU = telemetry.Reading(sample.at, "process.cpu", "%", "gopsutil", 100*(sample.cpu-old.cpu)/elapsed)
	}
}

func MeasureCPU(ctx context.Context, entry Entry) telemetry.Number {
	if entry.Started == nil {
		return entry.CPU
	}
	p := &process.Process{Pid: entry.PID}
	created, err := p.CreateTimeWithContext(ctx)
	if err != nil || created != entry.Started.UnixMilli() {
		return entry.CPU
	}
	first, ok := counters(ctx, p, entry.Started)
	if !ok {
		return entry.CPU
	}
	timer := time.NewTimer(160 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return entry.CPU
	case <-timer.C:
	}
	p = &process.Process{Pid: entry.PID}
	created, err = p.CreateTimeWithContext(ctx)
	if err == nil && created == entry.Started.UnixMilli() {
		if second, ok := counters(ctx, p, entry.Started); ok {
			updateCPU(&entry, first, second)
		}
	}
	return entry.CPU
}

// List samples each PID once. A one-shot consumer can ask for a second sample
// so its initial output has interval CPU measurements.
func (c *Collector) List(ctx context.Context, oneShot bool) ([]Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ids, err := platformProcessIDs(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]Entry, 0, len(ids))
	current := make(map[int32]sample, len(ids))
	for _, identity := range ids {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		id := identity.pid
		p := &process.Process{Pid: id}
		entry := snapshot(ctx, p, true)
		if entry.Name == "" {
			entry.Name = identity.name
		}
		if entry.Name == "" && entry.Started == nil && entry.Memory.Value == nil {
			// Keep inaccessible processes visible, but omit entries which have exited.
			if exists, err := process.PidExistsWithContext(ctx, id); err == nil && !exists {
				continue
			}
		}
		if value, ok := counters(ctx, p, entry.Started); ok {
			current[id] = value
			updateCPU(&entry, c.previous[id], value)
		}
		result = append(result, entry)
	}
	if oneShot && len(c.previous) == 0 && len(current) > 0 {
		timer := time.NewTimer(160 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case <-timer.C:
		}
		for i := range result {
			if err := ctx.Err(); err != nil {
				return result, err
			}
			entry := &result[i]
			p := &process.Process{Pid: entry.PID}
			created, err := p.CreateTimeWithContext(ctx)
			if err != nil || entry.Started == nil || created != entry.Started.UnixMilli() {
				continue
			}
			if value, ok := counters(ctx, p, entry.Started); ok {
				updateCPU(entry, current[entry.PID], value)
				current[entry.PID] = value
			}
		}
	}
	c.previous = current
	return result, nil
}

func Inspect(ctx context.Context, pid int32) (Detail, error) {
	if pid <= 0 {
		return Detail{}, errors.New("PID must be greater than zero")
	}
	p, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		return Detail{}, fmt.Errorf("inspect PID %d: %w", pid, err)
	}
	entry := snapshot(ctx, p, true)
	detail := Detail{Entry: entry}
	detail.Executable, detail.ExecutableError = p.ExeWithContext(ctx)
	if parent, err := p.PpidWithContext(ctx); err == nil {
		detail.ParentPID = &parent
	}
	if threads, err := p.NumThreadsWithContext(ctx); err == nil {
		detail.Threads = &threads
	}
	if started, err := (&process.Process{Pid: pid}).CreateTimeWithContext(ctx); err != nil ||
		entry.Started == nil || entry.Started.UnixMilli() != started {
		return detail, errors.New("process identity could not be verified during inspection")
	}
	return detail, ctx.Err()
}

type Sort string

const (
	ByCPU    Sort = "cpu"
	ByMemory Sort = "memory"
	ByPID    Sort = "pid"
)

func Filter(entries []Entry, search string, order Sort, runningOnly bool) []Entry {
	result := make([]Entry, 0, len(entries))
	search = strings.ToLower(strings.TrimSpace(search))
	for _, entry := range entries {
		if !strings.Contains(strings.ToLower(entry.Name), search) {
			continue
		}
		if runningOnly && !strings.EqualFold(entry.Status, "running") && entry.Status != "active" {
			continue
		}
		result = append(result, entry)
	}
	sort.SliceStable(result, func(i, j int) bool {
		a, b := result[i], result[j]
		switch order {
		case ByCPU:
			if cmp := compare(a.CPU.Value, b.CPU.Value); cmp != 0 {
				return cmp > 0
			}
		case ByMemory:
			if cmp := compare(a.Memory.Value, b.Memory.Value); cmp != 0 {
				return cmp > 0
			}
		}
		return a.PID < b.PID
	})
	return result
}

func compare[T uint64 | float64](a, b *T) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil || *a > *b:
		return 1
	case *a < *b:
		return -1
	default:
		return 0
	}
}
