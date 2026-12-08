// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"nacht/internal/audit"
	"nacht/internal/config"
	"nacht/internal/control"
	"nacht/internal/core"
	"nacht/internal/processes"
	"nacht/internal/scan"
	"nacht/internal/telemetry"
)

type Module struct{ ID, Label string }

func Modules() []Module {
	legacy := []Module{{"system", "System"}, {"processes", "Processes"}, {"storage", "Storage"}, {"diagnostics", "Diagnostics"}, {"services", "Services"}}
	if !control.ReadOnly {
		return legacy
	}
	legacy[0].Label = "Overview"
	return append(legacy, Module{"security", "Security"}, Module{"network", "Network"}, Module{"startup", "Startup"},
		Module{"hardware", "Hardware"}, Module{"providers", "Providers"}, Module{"reports", "Reports"}, Module{"settings", "Settings"},
		Module{"intelligence", "Intelligence"})
}

type ProcessProvider interface {
	List(context.Context, bool) ([]processes.Entry, error)
}

type Providers struct {
	Host         telemetry.HostProvider
	CPU          telemetry.CPUProvider
	Memory       telemetry.MemoryProvider
	Storage      telemetry.StorageProvider
	GPUs         []telemetry.GPUProvider
	Temperatures []telemetry.TemperatureProvider
	Fans         []telemetry.FanProvider
	Processes    ProcessProvider
}

type App struct {
	Settings  config.Settings
	Version   string
	Log       *slog.Logger
	Providers Providers
	Control   control.Manager
	Paths     config.Paths

	nativeDiscovery         bool
	registryOnce            sync.Once
	waveProvidersOnce       sync.Once
	waveProvidersErr        error
	registry                *core.Registry
	gpuIDs, tempIDs, fanIDs []string
	discoveryMu             sync.Mutex
	lastDiscovery           time.Time
	rulesMu                 sync.Mutex
	resourceRules           [3]resourceState
	scanOnce                sync.Once
	scanEngine              *scan.Engine
	scanError               error
	endpointMu              sync.Mutex
	endpointCache           endpointInventory
}

func New(s config.Settings, version string, logger *slog.Logger) *App {
	native := &telemetry.Native{SensorFile: s.Monitoring.SensorFile}
	dir, err := config.Directory()
	if err == nil {
		dir = filepath.Join(dir, "audit.jsonl")
	}
	a := &App{Settings: s, Version: version, Log: logger, nativeDiscovery: true,
		Providers: Providers{Host: native, CPU: native, Memory: native, Storage: native, Temperatures: []telemetry.TemperatureProvider{native},
			Fans: []telemetry.FanProvider{native}, Processes: &processes.Collector{}},
		Control: control.Manager{Platform: control.Native{}, Audit: audit.Log{Path: dir, Err: err}},
	}
	a.Providers.GPUs = []telemetry.GPUProvider{&telemetry.Nvidia{}}
	return a
}

const CollectionTimeout = 5 * time.Second
const OperationTimeout = 35 * time.Second

func (a *App) Registry() *core.Registry {
	a.registryOnce.Do(func() {
		a.registry = a.buildRegistry()
	})
	return a.registry
}

func (a *App) Discover(ctx context.Context, force bool) []core.Assessment {
	r := a.Registry()
	a.discoveryMu.Lock()
	a.lastDiscovery = time.Now()
	a.discoveryMu.Unlock()
	r.Poll(ctx, a.discoveryIDs(), true, force, true)
	return r.Capabilities()
}

func (a *App) discoveryIDs() []string {
	// Environment and native inventory can proceed while optional tools and permissions are checked.
	ids := []string{hostProvider, cpuProvider, memoryProvider, storageProvider, graphicsProvider, networkProvider}
	ids = append(ids, a.gpuIDs...)
	ids = append(ids, accessProvider, processProvider, serviceProvider)
	ids = append(ids, a.tempIDs...)
	return append(ids, a.fanIDs...)
}

func (a *App) maintainDiscovery(ctx context.Context) {
	r := a.Registry()
	a.discoveryMu.Lock()
	due := time.Since(a.lastDiscovery) >= a.Settings.RescanInterval()
	if due {
		a.lastDiscovery = time.Now()
	}
	a.discoveryMu.Unlock()
	if due {
		r.Poll(ctx, a.discoveryIDs(), true, false, false)
		return
	}
	r.Poll(ctx, []string{accessProvider}, false, false, false)
}

func (a *App) Snapshot(ctx context.Context) telemetry.Snapshot {
	ctx, cancel := context.WithTimeout(ctx, CollectionTimeout)
	defer cancel()
	r := a.Registry()
	r.Poll(ctx, a.monitorSources(), false, false, true)
	snapshot := a.makeSnapshot()
	if err := ctx.Err(); err != nil {
		for part, issue := range snapshot.Issues {
			if issue == "waiting for first collection" {
				snapshot.Issues[part] = err.Error()
			}
		}
	}
	return snapshot
}

func (a *App) monitorSources() []string {
	ids := []string{hostProvider, cpuProvider, memoryProvider, storageProvider}
	ids = append(ids, a.gpuIDs...)
	ids = append(ids, a.tempIDs...)
	return append(ids, a.fanIDs...)
}

// RunMonitoring drives collection independently of the TUI refresh rate.
func (a *App) RunMonitoring(ctx context.Context) {
	r := a.Registry()
	sources := a.monitorSources()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		a.maintainDiscovery(ctx)
		r.Poll(ctx, sources, false, false, false)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Monitor joins fast collections and uses the latest completed slow readings.
func (a *App) Monitor(ctx context.Context) telemetry.Snapshot {
	r := a.Registry()
	r.Poll(ctx, []string{hostProvider, cpuProvider, memoryProvider}, false, false, true)
	return a.makeSnapshot()
}

func (a *App) makeSnapshot() telemetry.Snapshot {
	at := time.Now()
	s := telemetry.Snapshot{
		CollectedAt: at, Issues: map[string]string{}, GPUs: []telemetry.GPU{}, Sensors: []telemetry.Sensor{}, Volumes: []telemetry.Volume{},
		CPU: telemetry.EmptyCPU(at, nil), Memory: telemetry.EmptyMemory(at, nil),
	}
	r := a.Registry()
	read := func(part, id string, enabled bool) any {
		if !enabled {
			s.Issues[part] = telemetry.ErrDisabled.Error()
			return nil
		}
		data, err := r.Data(id)
		if err != nil {
			s.Issues[part] = err.Error()
		}
		if data == nil && err == nil {
			s.Issues[part] = "waiting for first collection"
		}
		return data
	}
	if value, ok := read("host", hostProvider, a.Providers.Host != nil).(telemetry.Host); ok {
		s.Host = value
	}
	if !a.Settings.Monitoring.CPU {
		s.CPU = telemetry.EmptyCPU(at, telemetry.ErrDisabled)
	}
	if value, ok := read("cpu", cpuProvider, a.Settings.Monitoring.CPU).(telemetry.CPU); ok {
		s.CPU = value
	}
	if !a.Settings.Monitoring.Memory {
		s.Memory = telemetry.EmptyMemory(at, telemetry.ErrDisabled)
	}
	if value, ok := read("memory", memoryProvider, a.Settings.Monitoring.Memory).(telemetry.Memory); ok {
		s.Memory = value
	}
	if values, ok := read("storage", storageProvider, a.Settings.Monitoring.Storage).([]telemetry.Volume); ok && values != nil {
		s.Volumes = values
	}
	if !a.Settings.Monitoring.GPU.Enabled {
		s.Issues["gpu"] = telemetry.ErrDisabled.Error()
	} else if a.nativeDiscovery && !a.Settings.Monitoring.GPU.NvidiaSMI {
		s.Issues["gpu"] = "no GPU providers enabled"
	} else {
		s.GPUs, s.Issues["gpu"] = a.snapshotGPUs()
		if s.Issues["gpu"] == "" {
			delete(s.Issues, "gpu")
		}
	}
	for _, group := range []struct {
		part string
		ids  []string
		on   bool
	}{
		{"temperatures", a.tempIDs, a.Settings.Monitoring.Temperatures}, {"fans", a.fanIDs, a.Settings.Monitoring.Fans},
	} {
		if !group.on {
			s.Issues[group.part] = telemetry.ErrDisabled.Error()
			continue
		}
		var issues []error
		if len(group.ids) == 0 {
			issues = append(issues, errors.New("no sensor providers enabled"))
		}
		seen := map[string]int{}
		for _, id := range group.ids {
			data, err := r.Data(id)
			if err != nil {
				issues = append(issues, err)
			}
			sensors, _ := data.([]telemetry.Sensor)
			for _, sensor := range sensors {
				if i, ok := seen[sensor.ID]; ok {
					if s.Sensors[i].Reading.Value == nil {
						s.Sensors[i] = sensor
					}
					continue
				}
				seen[sensor.ID] = len(s.Sensors)
				s.Sensors = append(s.Sensors, sensor)
			}
		}
		if err := errors.Join(issues...); err != nil {
			s.Issues[group.part] = err.Error()
		} else if len(seen) == 0 {
			s.Issues[group.part] = "waiting for sensor readings"
		}
	}
	a.observeResources(s)
	return s
}

func (a *App) Volumes(ctx context.Context) ([]telemetry.Volume, error) {
	if !a.Settings.Monitoring.Storage {
		return []telemetry.Volume{}, telemetry.ErrDisabled
	}
	r := a.Registry()
	r.Poll(ctx, []string{storageProvider}, false, false, true)
	values, err := r.Data(storageProvider)
	volumes, _ := values.([]telemetry.Volume)
	if volumes == nil {
		volumes = []telemetry.Volume{}
	}
	return volumes, errors.Join(err, ctx.Err())
}

func (a *App) Processes(ctx context.Context, oneShot bool) ([]processes.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, CollectionTimeout)
	defer cancel()
	if oneShot {
		return a.Providers.Processes.List(ctx, true)
	}
	r := a.Registry()
	r.Poll(ctx, []string{processProvider}, false, false, true)
	values, err := r.Data(processProvider)
	entries, _ := values.([]processes.Entry)
	return entries, errors.Join(err, ctx.Err())
}

func (a *App) Services(ctx context.Context) ([]control.Service, error) {
	r := a.Registry()
	r.Poll(ctx, []string{serviceProvider}, false, false, true)
	values, err := r.Data(serviceProvider)
	entries, _ := values.([]control.Service)
	return entries, errors.Join(err, ctx.Err())
}

type Overview struct {
	Version      string             `json:"version"`
	System       telemetry.Snapshot `json:"system"`
	Platform     string             `json:"platform"`
	Permissions  string             `json:"permissions"`
	Terminal     string             `json:"terminal"`
	Capabilities []core.Assessment  `json:"capabilities"`
	Network      []NetworkInterface `json:"network_interfaces"`
}

func (a *App) Overview(ctx context.Context) Overview {
	capabilities := a.Discover(ctx, false)
	s := a.makeSnapshot()
	data, _ := a.Registry().Data(networkProvider)
	network, _ := data.([]NetworkInterface)
	if network == nil {
		network = []NetworkInterface{}
	}
	return Overview{Version: a.Version, System: s, Platform: platformName(), Permissions: a.Control.Platform.Permission(),
		Terminal: terminalName(), Capabilities: capabilities, Network: network}
}
