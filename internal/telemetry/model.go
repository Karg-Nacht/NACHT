// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"errors"
	"math"
	"time"
)

const (
	Available   = "available"
	Unavailable = "unavailable"
	Disabled    = "disabled"
)

var ErrDisabled = errors.New("disabled in configuration")

// Metric preserves exact counters in JSON and distinguishes a valid zero from a missing value.
type Metric[T uint64 | float64] struct {
	Name        string    `json:"name"`
	Value       *T        `json:"value"`
	Unit        string    `json:"unit"`
	Source      string    `json:"source"`
	CollectedAt time.Time `json:"collected_at"`
	Status      string    `json:"status"`
	Error       string    `json:"error,omitempty"`
}

type Number = Metric[float64]
type Bytes = Metric[uint64]

func Reading[T uint64 | float64](at time.Time, name, unit, source string, value T) Metric[T] {
	if raw, ok := any(value).(float64); ok && (math.IsNaN(raw) || math.IsInf(raw, 0)) {
		return Missing[T](at, name, unit, source, errors.New("measurement is not finite"))
	}
	return Metric[T]{Name: name, Unit: unit, Source: source, CollectedAt: at, Value: &value, Status: Available}
}

func Missing[T uint64 | float64](at time.Time, name, unit, source string, err error) Metric[T] {
	m := Metric[T]{Name: name, Unit: unit, Source: source, CollectedAt: at, Status: Unavailable}
	if err != nil {
		m.Error = err.Error()
	}
	if errors.Is(err, ErrDisabled) {
		m.Status = Disabled
	}
	return m
}

type CPU struct {
	Manufacturer string   `json:"manufacturer"`
	Model        string   `json:"model"`
	Physical     int      `json:"physical_cores"`
	Logical      int      `json:"logical_cores"`
	Usage        Number   `json:"usage"`
	PerCore      []Number `json:"per_logical_cpu"`
	Current      Number   `json:"current_frequency"`
	Max          Number   `json:"maximum_frequency"`
	Power        Number   `json:"package_power"`
	Load         []Number `json:"load_averages"`
}

type Memory struct {
	Total     Bytes  `json:"total"`
	Used      Bytes  `json:"used"`
	Available Bytes  `json:"available"`
	Cached    Bytes  `json:"cached"`
	Usage     Number `json:"usage"`
	SwapTotal Bytes  `json:"swap_total"`
	SwapUsed  Bytes  `json:"swap_used"`
	SwapUsage Number `json:"swap_usage"`
}

type GPU struct {
	ID           string `json:"id"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	Driver       string `json:"driver"`
	Usage        Number `json:"usage"`
	VRAMTotal    Bytes  `json:"vram_total"`
	VRAMUsed     Bytes  `json:"vram_used"`
	VRAMFree     Bytes  `json:"vram_available"`
	Temperature  Number `json:"temperature"`
	Fan          Number `json:"fan"`
	Power        Number `json:"power"`
	CoreClock    Number `json:"core_clock"`
	MemoryClock  Number `json:"memory_clock"`
}

type Sensor struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Reading Number `json:"reading"`
}

type Volume struct {
	Device    string `json:"device"`
	Physical  string `json:"physical_device,omitempty"`
	Mount     string `json:"mount"`
	Type      string `json:"filesystem"`
	Total     Bytes  `json:"total"`
	Used      Bytes  `json:"used"`
	Available Bytes  `json:"available"`
	Usage     Number `json:"usage"`
}

type Host struct {
	OS           string    `json:"os"`
	Version      string    `json:"version"`
	Kernel       string    `json:"kernel"`
	Architecture string    `json:"architecture"`
	Hostname     string    `json:"hostname"`
	Uptime       uint64    `json:"uptime_seconds"`
	Boot         time.Time `json:"boot_time"`
	User         string    `json:"user"`
	Processes    uint64    `json:"process_count"`
}

type Snapshot struct {
	CollectedAt time.Time         `json:"collected_at"`
	Host        Host              `json:"host"`
	CPU         CPU               `json:"cpu"`
	Memory      Memory            `json:"memory"`
	GPUs        []GPU             `json:"gpus"`
	Sensors     []Sensor          `json:"sensors"`
	Volumes     []Volume          `json:"volumes"`
	Issues      map[string]string `json:"issues"`
}

type Capability struct {
	Source  string
	Metrics []string
	Err     error
}

type CPUProvider interface {
	CPU(context.Context) (CPU, error)
}
type MemoryProvider interface {
	Memory(context.Context) (Memory, error)
}
type GPUProvider interface {
	Capability() Capability
	GPUs(context.Context) ([]GPU, error)
}
type TemperatureProvider interface {
	Temperatures(context.Context) ([]Sensor, error)
}
type FanProvider interface {
	Fans(context.Context) ([]Sensor, error)
}
type StorageProvider interface {
	Volumes(context.Context) ([]Volume, error)
}
type HostProvider interface {
	Host(context.Context) (Host, error)
}
