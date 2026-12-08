// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"runtime"
	"strings"
	"time"

	"nacht/internal/control"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/processes"
	"nacht/internal/telemetry"
)

const (
	hostProvider     = "os-host"
	cpuProvider      = "os-cpu"
	memoryProvider   = "os-memory"
	storageProvider  = "os-volumes"
	graphicsProvider = "os-graphics"
	networkProvider  = "os-network"
	processProvider  = "os-processes"
	serviceProvider  = "os-services"
	accessProvider   = "os-access"
)

type capSpec struct {
	id, name, description, unit, permission string
}

func (a *App) buildRegistry() *core.Registry {
	r := core.New(runtime.GOOS, a.Settings.Preferences(), a.Settings.Providers.FallbackEnabled, a.Log)
	platforms := []string{"windows", "linux"}
	registeredCapabilities := map[string]struct{}{}
	refresh := time.Duration(max(1, a.Settings.General.RefreshInterval)) * time.Second
	register := func(id, name, category string, priority int, interval, timeout time.Duration, specs []capSpec, probe func(context.Context) error, collect func(context.Context) (core.Observation, error)) {
		ids := make([]string, len(specs))
		for i, spec := range specs {
			ids[i] = spec.id
			if _, seen := registeredCapabilities[spec.id]; seen {
				continue
			}
			registeredCapabilities[spec.id] = struct{}{}
			permissions := []string{}
			if spec.permission != "" {
				permissions = append(permissions, spec.permission)
			}
			supported := platforms
			if spec.id == "cpu.power" {
				supported = []string{"linux"}
			}
			if err := r.RegisterCapability(core.Capability{ID: spec.id, Name: spec.name, Category: category, Description: spec.description,
				Unit: spec.unit, Platforms: supported, Permissions: permissions}); err != nil {
				panic(err)
			}
		}
		if err := r.Register(core.Provider{Metadata: core.Metadata{ID: id, Name: name, Platforms: platforms, Capabilities: ids,
			Priority: priority, Interval: interval, Timeout: timeout}, Probe: probe, Collect: collect}); err != nil {
			panic(err)
		}
	}
	var disabled = func(ctx context.Context) error {
		return core.Failure{Status: core.Disabled, Err: telemetry.ErrDisabled}
	}
	enabled := func(on bool) func(context.Context) error {
		if !on {
			return disabled
		}
		return nil
	}
	if p := a.Providers.Host; p != nil {
		register(hostProvider, "OS host information", "system", 100, max(refresh, 15*time.Second), time.Second,
			[]capSpec{{"system.identity", "System identity", "Operating system, kernel, architecture and host", "", ""}},
			nil, func(ctx context.Context) (core.Observation, error) {
				value, err := p.Host(ctx)
				var sample any
				if value.Hostname != "" || value.Kernel != "" {
					sample = value
				}
				return observation(value, countSample("system.identity", sample, err)), err
			})
	}
	if p := a.Providers.CPU; p != nil {
		register(cpuProvider, "OS processor counters", "cpu", 100, refresh, time.Second, []capSpec{
			{"cpu.identification", "CPU identification", "Processor model and manufacturer", "", ""},
			{"cpu.utilization", "CPU utilization", "Total CPU utilization", "%", ""},
			{"cpu.frequency", "CPU frequency", "Current and maximum CPU frequency", "MHz", ""},
			{"cpu.cores", "CPU cores", "Physical and logical CPU counts", "cores", ""},
			{"cpu.power", "CPU package power", "Package-level power measurement", "W", "Readable powercap counters on Linux"},
		}, enabled(a.Settings.Monitoring.CPU), func(ctx context.Context) (core.Observation, error) {
			value, err := p.CPU(ctx)
			var identity any
			if value.Model != "" {
				identity = value.Model
			}
			physical, logical := missingCount(value.Physical), missingCount(value.Logical)
			return observation(value, countSample("cpu.identification", identity, err),
				metric("cpu.utilization", "", value.Usage), metric("cpu.frequency", "current", value.Current), metric("cpu.frequency", "maximum", value.Max),
				sampleFor("cpu.cores", "physical", physical, err), sampleFor("cpu.cores", "logical", logical, err),
				metric("cpu.power", "", value.Power)), err
		})
	}
	if p := a.Providers.Memory; p != nil {
		register(memoryProvider, "OS memory counters", "memory", 100, refresh, time.Second, []capSpec{
			{"memory.total", "Total memory", "Physical memory capacity", "bytes", ""},
			{"memory.used", "Used memory", "Physical memory in use", "bytes", ""},
			{"memory.available", "Available memory", "Physical memory available", "bytes", ""},
			{"memory.utilization", "Memory utilization", "Percentage of physical memory in use", "%", ""},
		}, enabled(a.Settings.Monitoring.Memory), func(ctx context.Context) (core.Observation, error) {
			value, err := p.Memory(ctx)
			return observation(value, metric("memory.total", "", value.Total), metric("memory.used", "", value.Used),
				metric("memory.available", "", value.Available), metric("memory.utilization", "", value.Usage)), err
		})
	}
	if p := a.Providers.Storage; p != nil {
		register(storageProvider, "OS volume APIs", "storage", 100, a.Settings.StorageInterval(), 2*time.Second, []capSpec{
			{"storage.volumes", "Mounted volumes", "Visible mounts and physical backing where exposed", "volumes", ""},
			{"storage.usage", "Volume utilization", "Capacity utilization for each mounted volume", "%", "Volume metadata access"},
			{"storage.filesystem", "Filesystems", "Filesystem type for each visible mount", "", "Volume metadata access"},
		}, enabled(a.Settings.Monitoring.Storage), func(ctx context.Context) (core.Observation, error) {
			value, err := p.Volumes(ctx)
			return volumeObservation(value, err), err
		})
	}
	if a.nativeDiscovery {
		register(graphicsProvider, "OS graphics inventory", "gpu", 100, a.Settings.RescanInterval(), time.Second, []capSpec{gpuSpecs[0]},
			nil, func(ctx context.Context) (core.Observation, error) {
				values, err := telemetry.Graphics(ctx)
				result := observation(values)
				for _, value := range values {
					result.Samples = append(result.Samples, sampleFor("gpu.identification", value.ID, value, nil))
				}
				return result, err
			})
	}
	for i, p := range a.Providers.GPUs {
		id := "nvidia-smi"
		if _, native := p.(*telemetry.Nvidia); !native {
			id = p.Capability().Source
		}
		if id == "" {
			id = "gpu-adapter"
		}
		if i > 0 {
			id = fmt.Sprintf("%s-%d", id, i+1)
		}
		a.gpuIDs = append(a.gpuIDs, id)
		register(id, id, "gpu", 90-i, a.Settings.GPUInterval(), 2300*time.Millisecond, gpuSpecs,
			func(ctx context.Context) error {
				if !a.Settings.Monitoring.GPU.Enabled || id == "nvidia-smi" && a.nativeDiscovery && !a.Settings.Monitoring.GPU.NvidiaSMI {
					return disabled(ctx)
				}
				return p.Capability().Err
			}, func(ctx context.Context) (core.Observation, error) {
				values, err := p.GPUs(ctx)
				return gpuObservation(values), err
			})
	}
	a.registerSensors(register, enabled)
	a.registerInspection(register)
	return r
}

var gpuSpecs = []capSpec{
	{"gpu.identification", "GPU identification", "Display adapter inventory", "", ""},
	{"gpu.utilization", "GPU utilization", "Per-device graphics engine utilization", "%", "Driver telemetry access"},
	{"gpu.temperature", "GPU temperature", "Per-device temperature", "°C", "Driver telemetry access"},
	{"gpu.vram", "GPU memory", "Total, used and available VRAM per device", "bytes", "Driver telemetry access"},
	{"gpu.power", "GPU power", "Per-device power draw", "W", "Driver telemetry access"},
	{"gpu.frequency", "GPU frequency", "Per-device graphics and memory clocks", "MHz", "Driver telemetry access"},
	{"gpu.fan_speed", "GPU fan speed", "Per-device fan speed", "%", "Driver telemetry access"},
}

func gpuObservation(values []telemetry.GPU) core.Observation {
	result := observation(values)
	for _, g := range values {
		result.Samples = append(result.Samples,
			sampleFor("gpu.identification", g.ID, telemetry.GraphicsAdapter{ID: g.ID, Manufacturer: g.Manufacturer, Model: g.Model}, nil),
			metric("gpu.utilization", g.ID, g.Usage), metric("gpu.temperature", g.ID, g.Temperature),
			metric("gpu.vram", g.ID+"/total", g.VRAMTotal), metric("gpu.vram", g.ID+"/used", g.VRAMUsed), metric("gpu.vram", g.ID+"/available", g.VRAMFree),
			metric("gpu.power", g.ID, g.Power), metric("gpu.frequency", g.ID+"/graphics", g.CoreClock),
			metric("gpu.frequency", g.ID+"/memory", g.MemoryClock), metric("gpu.fan_speed", g.ID, g.Fan))
	}
	return result
}

func volumeObservation(values []telemetry.Volume, err error) core.Observation {
	result := observation(values, countSample("storage.volumes", missingCount(len(values)), err))
	for _, v := range values {
		var filesystem any
		if v.Type != "" {
			filesystem = v.Type
		}
		result.Samples = append(result.Samples, metric("storage.usage", v.Mount, v.Usage), sampleFor("storage.filesystem", v.Mount, filesystem, nil))
	}
	return result
}

type registerProvider func(string, string, string, int, time.Duration, time.Duration, []capSpec, func(context.Context) error, func(context.Context) (core.Observation, error))

func (a *App) registerSensors(register registerProvider, enabled func(bool) func(context.Context) error) {
	add := func(base, name, id, unit string, i int, probe func(context.Context) error, collect func(context.Context) ([]telemetry.Sensor, error)) string {
		provider := base
		if i > 0 {
			provider = fmt.Sprintf("%s-%d", base, i+1)
		}
		specs := []capSpec{{id, name, "Sensor readings exposed by the platform", unit, "Readable sensor interface"}}
		if id == "sensors.temperature" {
			specs = append(specs, capSpec{"cpu.temperature", "CPU temperature", "Recognized CPU package and control sensors", "°C", "Readable CPU temperature sensor"})
		}
		register(provider, name, "sensors", 100-i, max(2*time.Second, a.Settings.GPUInterval()), time.Second, specs, probe,
			func(ctx context.Context) (core.Observation, error) {
				values, err := collect(ctx)
				result := observation(values)
				for _, value := range values {
					result.Samples = append(result.Samples, metric(id, value.ID, value.Reading))
				}
				if id == "sensors.temperature" {
					temperature := telemetry.CPUTemperature(values)
					sample := metric("cpu.temperature", "", temperature)
					if sample.Value == nil {
						sample.Reason = "no readable CPU package sensor recognized"
					}
					result.Samples = append(result.Samples, sample)
				}
				return result, err
			})
		return provider
	}
	for i, p := range a.Providers.Temperatures {
		a.tempIDs = append(a.tempIDs, add("os-temperature", "Temperature sensors", "sensors.temperature", "°C", i, enabled(a.Settings.Monitoring.Temperatures), p.Temperatures))
	}
	for i, p := range a.Providers.Fans {
		a.fanIDs = append(a.fanIDs, add("os-fans", "Fan sensors", "sensors.fan", "RPM", i, enabled(a.Settings.Monitoring.Fans), p.Fans))
	}
}

func observation(data any, samples ...core.Sample) core.Observation {
	return core.Observation{Data: data, Samples: samples}
}

func missingCount(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

func countSample(id string, value any, err error) core.Sample {
	sample := sampleFor(id, "", value, err)
	if err != nil {
		sample.Missing = core.MissingReason(sample.Status, err)
		if errors.Is(err, os.ErrNotExist) {
			sample.Missing = evidence.SourceAbsent
		}
	}
	return sample
}

func sampleFor(id, entity string, value any, err error) core.Sample {
	s := core.Sample{Capability: id, Entity: entity, Value: value, Status: core.Available}
	if value == nil {
		s.Status = core.Unavailable
	}
	if err != nil {
		s.Reason = err.Error()
		switch {
		case value != nil:
			s.Status = core.Partial
		case errors.Is(err, control.ErrPermission), errors.Is(err, os.ErrPermission):
			s.Status = core.Restricted
		case errors.Is(err, control.ErrUnsupported):
			s.Status = core.Unsupported
		case errors.Is(err, telemetry.ErrDisabled):
			s.Status = core.Disabled
		}
	}
	return s
}

func metric[T uint64 | float64](id, entity string, m telemetry.Metric[T]) core.Sample {
	s := core.Sample{Capability: id, Entity: entity, Unit: m.Unit, Timestamp: m.CollectedAt, Status: core.Status(m.Status), Reason: m.Error}
	if m.Value != nil {
		s.Value = *m.Value
	}
	return s
}

type NetworkInterface struct {
	Name      string   `json:"name"`
	Index     int      `json:"index"`
	MTU       int      `json:"mtu"`
	Up        bool     `json:"up"`
	Loopback  bool     `json:"loopback"`
	Addresses []string `json:"addresses"`
}

func collectNetwork(ctx context.Context) (core.Observation, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return core.Observation{}, err
	}
	values := []NetworkInterface{}
	result := core.Observation{}
	var issues []error
	for _, i := range interfaces {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		value := NetworkInterface{Name: i.Name, Index: i.Index, MTU: i.MTU, Up: i.Flags&net.FlagUp != 0, Loopback: i.Flags&net.FlagLoopback != 0, Addresses: []string{}}
		addresses, err := i.Addrs()
		for _, address := range addresses {
			value.Addresses = append(value.Addresses, address.String())
		}
		values = append(values, value)
		var list any
		if err == nil {
			list = value.Addresses
		}
		result.Samples = append(result.Samples, sampleFor("network.interfaces", i.Name, value, nil), sampleFor("network.addresses", i.Name, list, err))
		if err != nil {
			issues = append(issues, err)
		}
	}
	result.Data = values
	return result, errors.Join(issues...)
}

func (a *App) registerInspection(register registerProvider) {
	if a.Providers.Processes != nil {
		register(processProvider, "OS process table", "process", 100, a.Settings.ProcessInterval(), 2*time.Second, []capSpec{
			{"process.list", "Process list", "Processes visible to this session", "processes", "Process enumeration"},
		}, nil, func(ctx context.Context) (core.Observation, error) {
			values, err := a.Providers.Processes.List(ctx, false)
			var count any
			if values != nil {
				count = len(values)
			}
			return observation(values, countSample("process.list", count, err)), err
		})
	}
	if a.Control.Platform != nil {
		register(serviceProvider, "OS service manager", "services", 100, 8*time.Second, 2*time.Second, []capSpec{
			{"services.list", "Service list", "Services visible to the current account", "services", "Service enumeration"},
			{"services.status", "Service status", "States reported by the service manager", "services", "Service status access"},
			{"services.control", "Service control", "Start, stop and restart with explicit confirmation", "", "Target-specific service rights"},
		}, func(ctx context.Context) error { return capabilityError(a.Control.Platform.ServiceCapability(ctx)) }, func(ctx context.Context) (core.Observation, error) {
			values, err := a.Control.Platform.Services(ctx)
			var count any
			if values != nil {
				count = len(values)
			}
			statusCount := 0
			for _, value := range values {
				if value.Status != "" && value.Status != "not loaded" {
					statusCount++
				}
			}
			status := countSample("services.status", missingCount(statusCount), err)
			if err == nil && values != nil && len(values) == 0 {
				status = countSample("services.status", 0, nil)
			}
			action := targetAccess("services.control", err)
			if control.ReadOnly {
				action = targetAccess("services.control", control.ErrReadOnly)
			}
			if runtime.GOOS == "linux" && os.Geteuid() != 0 && err == nil {
				action = core.Sample{Capability: "services.control", Status: core.Restricted, Reason: "service changes require running NACHT as root"}
			}
			return observation(values, countSample("services.list", count, err), status, action), capabilityError(err)
		})
	}
	if a.nativeDiscovery {
		register(networkProvider, "Local network interfaces", "network", 100, a.Settings.RescanInterval(), time.Second, []capSpec{
			{"network.interfaces", "Network interfaces", "Interfaces known to the operating system", "", ""},
			{"network.addresses", "Network addresses", "Configured local addresses by interface", "", "Interface address metadata"},
		}, nil, collectNetwork)
		register(accessProvider, "Local process permissions", "process", 100, a.Settings.HealthInterval(), time.Second, []capSpec{
			{"process.inspect", "Process inspection", "Inspect identity and metadata for a specific process", "", "Target-specific metadata access"},
			{"process.terminate", "Process termination", "Confirmed process exit or force termination", "", "Target-specific process rights"},
		}, nil, func(ctx context.Context) (core.Observation, error) {
			d, err := processes.Inspect(ctx, int32(os.Getpid()))
			var state any
			if err == nil && d.Name != "" {
				state = "current process readable"
			}
			inspect := countSample("process.inspect", state, err)
			if state != nil && (d.Executable == "" || d.Started == nil) {
				inspect.Status, inspect.Reason = core.Partial, "some process metadata unavailable"
			}
			terminate := targetAccess("process.terminate", control.ProcessControlCapability(ctx))
			result := observation(nil, inspect, terminate)
			if runtime.GOOS == "windows" {
				field := evidence.Observation{Field: evidence.Field{ID: "process.executable_path_presence", Scope: "current-process"},
					Provider: accessProvider, State: evidence.Missing, Reason: evidence.Unknown}
				field.SetTime(time.Now())
				if err == nil && d.Executable != "" {
					present := int64(1)
					field.State, field.Reason, field.Value = evidence.Observed, "", &present
				} else if err == nil && d.ExecutableError != nil {
					field.Reason = evidence.FromError(d.ExecutableError)
					field.Native = evidence.Code(d.ExecutableError, "win32")
				}
				result.Fields = []evidence.Observation{field}
			}
			return result, err
		})
	}
}

func targetAccess(id string, err error) core.Sample {
	if errors.Is(err, control.ErrReadOnly) {
		return core.Sample{Capability: id, Status: core.Disabled, Reason: "READ_ONLY_MODE"}
	}
	if err != nil {
		return countSample(id, nil, err)
	}
	return core.Sample{Capability: id, Status: core.Partial, Value: "available for eligible targets", Reason: "permission is verified on the specific target before confirmation"}
}

func capabilityError(err error) error {
	switch {
	case errors.Is(err, control.ErrUnsupported):
		return core.Failure{Status: core.Unsupported, Err: err}
	case errors.Is(err, control.ErrPermission):
		return core.Failure{Status: core.Restricted, Err: err}
	}
	return err
}

func terminalName() string {
	if name := os.Getenv("TERM"); name != "" {
		return name
	}
	if os.Getenv("WT_SESSION") != "" {
		return "Windows Terminal"
	}
	if strings.EqualFold(runtime.GOOS, "windows") {
		return "Windows console or redirected output"
	}
	return "unspecified"
}

func platformName() string { return runtime.GOOS + "/" + runtime.GOARCH }
