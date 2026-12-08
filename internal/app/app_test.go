// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"nacht/internal/config"
	"nacht/internal/control"
	"nacht/internal/telemetry"
)

type mockHost struct{}

func (mockHost) Host(context.Context) (telemetry.Host, error) {
	return telemetry.Host{Hostname: "test-machine", Kernel: "test-kernel"}, nil
}

type mockCPU struct{}

func (mockCPU) CPU(ctx context.Context) (telemetry.CPU, error) {
	<-ctx.Done()
	return telemetry.EmptyCPU(time.Now(), ctx.Err()), ctx.Err()
}

type mockMemory struct{}

func (mockMemory) Memory(context.Context) (telemetry.Memory, error) {
	m := telemetry.EmptyMemory(time.Now(), nil)
	m.Total = telemetry.Reading(time.Now(), "memory.total", "bytes", "test", uint64(32768))
	return m, nil
}

type mockStorage struct{}

func (mockStorage) Volumes(context.Context) ([]telemetry.Volume, error) {
	at := time.Now()
	return []telemetry.Volume{{Mount: "/fixture", Total: telemetry.Reading(at, "volume.total", "bytes", "test", uint64(100)),
		Available: telemetry.Reading(at, "volume.available", "bytes", "test", uint64(10))}}, nil
}

type mockSensor struct{ value telemetry.Number }

func (m mockSensor) Temperatures(context.Context) ([]telemetry.Sensor, error) {
	return []telemetry.Sensor{{ID: "cpu-package", Reading: m.value}}, nil
}

type mockPlatform struct{}

func (mockPlatform) Services(context.Context) ([]control.Service, error) {
	return nil, control.ErrUnsupported
}
func (mockPlatform) Service(context.Context, string) (control.Service, error) {
	return control.Service{}, control.ErrUnsupported
}
func (mockPlatform) ServiceCapability(context.Context) error { return control.ErrUnsupported }
func (mockPlatform) Permission() string                      { return "fixture standard user" }
func (mockPlatform) Prepare(context.Context, control.Request) (control.Prepared, error) {
	return nil, errors.New("test must never prepare an operation")
}

func TestSnapshotIsolatesFailureAndPreservesMeasurements(t *testing.T) {
	a := &App{Settings: config.Defaults(), Control: control.Manager{Platform: mockPlatform{}}}
	a.Settings.Monitoring.GPU.Enabled, a.Settings.Monitoring.Fans = false, false
	at := time.Now()
	a.Providers = Providers{Host: mockHost{}, CPU: mockCPU{}, Memory: mockMemory{}, Storage: mockStorage{},
		Temperatures: []telemetry.TemperatureProvider{
			mockSensor{telemetry.Missing[float64](at, "cpu", "°C", "test-one", errors.New("no reading"))},
			mockSensor{telemetry.Reading(at, "cpu", "°C", "test-two", 31.0)},
		}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	s := a.Snapshot(ctx)
	if s.Host.Hostname != "test-machine" || s.Memory.Total.Value == nil || *s.Memory.Total.Value != 32768 ||
		s.CPU.Usage.Value != nil || !strings.Contains(s.Issues["cpu"], "deadline") || len(s.Sensors) != 1 ||
		s.Sensors[0].Reading.Value == nil || *s.Sensors[0].Reading.Value != 31 {
		t.Fatalf("snapshot=%+v", s)
	}
	statuses := map[string]string{}
	for _, check := range a.Checks(context.Background(), s) {
		statuses[check.Name] = check.Status
	}
	if statuses["CPU metrics"] != Unavailable || statuses["Memory metrics"] != OK ||
		statuses["Disk space /fixture"] != Warning || statuses["Service manager"] != Unavailable {
		t.Fatalf("statuses=%v", statuses)
	}
}
