// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"errors"
	"fmt"
	"os/user"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

type Native struct {
	cpuMu       sync.Mutex
	identity    CPU
	identityAt  time.Time
	cpuTimes    []cpu.TimesStat
	energy      map[string]energySample
	sensorMu    sync.Mutex
	sensorCache []Sensor
	sensorAt    time.Time
	sensorErr   error
	SensorFile  string
}

type energySample struct {
	at          time.Time
	microjoules uint64
}

func EmptyCPU(at time.Time, err error) CPU {
	return CPU{
		Usage:   Missing[float64](at, "cpu.usage", "%", "gopsutil", err),
		Current: Missing[float64](at, "cpu.frequency.current", "MHz", "os", err),
		Max:     Missing[float64](at, "cpu.frequency.max", "MHz", "os", err),
		Power:   Missing[float64](at, "cpu.package.power", "W", "os", err),
		PerCore: []Number{}, Load: []Number{},
	}
}

func (n *Native) CPU(ctx context.Context) (CPU, error) {
	n.cpuMu.Lock()
	defer n.cpuMu.Unlock()
	at := time.Now()
	result := EmptyCPU(at, nil)
	if at.Sub(n.identityAt) > 10*time.Minute {
		info, err := cpu.InfoWithContext(ctx)
		if err == nil && len(info) > 0 {
			n.identity.Model, n.identity.Manufacturer = info[0].ModelName, info[0].VendorID
			switch n.identity.Manufacturer {
			case "AuthenticAMD":
				n.identity.Manufacturer = "AMD"
			case "GenuineIntel":
				n.identity.Manufacturer = "Intel"
			}
			n.identityAt = at
		}
		n.identity.Physical, _ = cpu.CountsWithContext(ctx, false)
		n.identity.Logical, _ = cpu.CountsWithContext(ctx, true)
	}
	result.Model, result.Manufacturer = n.identity.Model, n.identity.Manufacturer
	result.Physical, result.Logical = n.identity.Physical, n.identity.Logical
	current, maximum := platformFrequency(ctx)
	if current > 0 {
		result.Current = Reading(at, "cpu.frequency.current", "MHz", runtime.GOOS, current)
	}
	if maximum > 0 {
		result.Max = Reading(at, "cpu.frequency.max", "MHz", runtime.GOOS, maximum)
	}
	watts, powerAvailable := n.packagePower(ctx)
	if powerAvailable {
		result.Power = Reading(at, "cpu.package.power", "W", "powercap", watts)
	}
	if runtime.GOOS == "linux" {
		averages, err := load.AvgWithContext(ctx)
		for i, window := range []int{1, 5, 15} {
			name := fmt.Sprintf("cpu.load.%dm", window)
			if err != nil {
				result.Load = append(result.Load, Missing[float64](at, name, "load", "gopsutil", err))
			} else {
				result.Load = append(result.Load, Reading(at, name, "load", "gopsutil", []float64{averages.Load1, averages.Load5, averages.Load15}[i]))
			}
		}
	}
	previous := n.cpuTimes
	warming := len(previous) == 0
	if warming {
		var err error
		previous, err = cpu.TimesWithContext(ctx, true)
		if err != nil {
			result.Usage = Missing[float64](at, "cpu.usage", "%", "gopsutil", err)
			return result, err
		}
		timer := time.NewTimer(160 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			result.Usage = Missing[float64](at, "cpu.usage", "%", "gopsutil", ctx.Err())
			return result, ctx.Err()
		case <-timer.C:
		}
	}
	times, err := cpu.TimesWithContext(ctx, true)
	if err != nil {
		result.Usage = Missing[float64](at, "cpu.usage", "%", "gopsutil", err)
		return result, err
	}
	n.cpuTimes = times
	if !powerAvailable && warming {
		if watts, ok := n.packagePower(ctx); ok {
			result.Power = Reading(time.Now(), "cpu.package.power", "W", "powercap", watts)
		}
	}
	previousByID := make(map[string]cpu.TimesStat, len(previous))
	for _, sample := range previous {
		previousByID[sample.CPU] = sample
	}
	at = time.Now()
	var total, busy float64
	for _, now := range times {
		name := "cpu.usage." + now.CPU
		old, found := previousByID[now.CPU]
		elapsed := cpuTotal(now) - cpuTotal(old)
		active := elapsed - (now.Idle - old.Idle) - (now.Iowait - old.Iowait)
		if !found || elapsed <= 0 || active < 0 || active > elapsed {
			result.PerCore = append(result.PerCore, Missing[float64](at, name, "%", "gopsutil", nil))
			continue
		}
		total, busy = total+elapsed, busy+active
		result.PerCore = append(result.PerCore, Reading(at, name, "%", "gopsutil", 100*active/elapsed))
	}
	if total == 0 {
		err = errors.New("CPU counters did not provide a usable interval")
		result.Usage = Missing[float64](at, "cpu.usage", "%", "gopsutil", err)
		return result, err
	}
	result.Usage = Reading(at, "cpu.usage", "%", "gopsutil", 100*busy/total)
	if result.Model == "" || result.Physical <= 0 {
		return result, errors.New("some CPU identification data is unavailable")
	}
	return result, nil
}

func cpuTotal(t cpu.TimesStat) float64 {
	return t.User + t.System + t.Idle + t.Nice + t.Iowait + t.Irq + t.Softirq + t.Steal
}

func EmptyMemory(at time.Time, err error) Memory {
	bytes := func(name string) Bytes { return Missing[uint64](at, name, "bytes", "gopsutil", err) }
	pct := func(name string) Number { return Missing[float64](at, name, "%", "gopsutil", err) }
	return Memory{bytes("memory.total"), bytes("memory.used"), bytes("memory.available"), bytes("memory.cached"),
		pct("memory.usage"), bytes("swap.total"), bytes("swap.used"), pct("swap.usage")}
}

func (n *Native) Memory(ctx context.Context) (Memory, error) {
	at := time.Now()
	info, memoryErr := mem.VirtualMemoryWithContext(ctx)
	result := EmptyMemory(at, memoryErr)
	if memoryErr == nil {
		result.Total = Reading(at, "memory.total", "bytes", "gopsutil", info.Total)
		result.Used = Reading(at, "memory.used", "bytes", "gopsutil", info.Used)
		result.Available = Reading(at, "memory.available", "bytes", "gopsutil", info.Available)
		result.Usage = Reading(at, "memory.usage", "%", "gopsutil", info.UsedPercent)
		if runtime.GOOS == "linux" {
			result.Cached = Reading(at, "memory.cached", "bytes", "gopsutil", info.Cached)
		}
	}
	swap, swapErr := platformSwap(ctx)
	if swapErr == nil {
		result.SwapTotal = Reading(at, "swap.total", "bytes", "gopsutil", swap.Total)
		result.SwapUsed = Reading(at, "swap.used", "bytes", "gopsutil", swap.Used)
		if swap.Total != 0 {
			result.SwapUsage = Reading(at, "swap.usage", "%", "gopsutil", swap.UsedPercent)
		} else {
			result.SwapUsage = Missing[float64](at, "swap.usage", "%", "gopsutil", errors.New("no swap or pagefile configured"))
		}
	} else {
		result.SwapTotal = Missing[uint64](at, "swap.total", "bytes", "gopsutil", swapErr)
		result.SwapUsed = Missing[uint64](at, "swap.used", "bytes", "gopsutil", swapErr)
		result.SwapUsage = Missing[float64](at, "swap.usage", "%", "gopsutil", swapErr)
	}
	return result, errors.Join(memoryErr, swapErr)
}

func (n *Native) Host(ctx context.Context) (Host, error) {
	result := Host{OS: runtime.GOOS, Architecture: runtime.GOARCH}
	info, err := host.InfoWithContext(ctx)
	if info != nil {
		if info.Platform != "" {
			result.OS = info.Platform
		}
		result.Version, result.Kernel, result.Hostname = info.PlatformVersion, info.KernelVersion, info.Hostname
		result.Uptime, result.Processes = info.Uptime, info.Procs
		if info.BootTime != 0 {
			result.Boot = time.Unix(int64(info.BootTime), 0)
		}
	}
	account, userErr := user.Current()
	if userErr == nil {
		result.User = account.Username
	}
	return result, errors.Join(err, userErr)
}

type partition struct {
	device, mount, filesystem, nativeID string
}

type volumeStats struct {
	total, used, available uint64
	percent                float64
}

func (n *Native) Volumes(ctx context.Context) ([]Volume, error) {
	partitions, partitionErr := platformPartitions(ctx)
	result := make([]Volume, 0, len(partitions))
	seen := map[string]bool{}
	for _, p := range partitions {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if seen[p.mount] {
			continue
		}
		seen[p.mount] = true
		at := time.Now()
		u, err := platformVolumeStats(ctx, p.mount)
		v := Volume{Device: p.device, Mount: p.mount, Type: p.filesystem}
		if err == nil && u.total > 0 {
			v.Physical = physicalDevice(p)
			v.Total = Reading(at, "volume.total", "bytes", volumeSource, u.total)
			v.Used = Reading(at, "volume.used", "bytes", volumeSource, u.used)
			v.Available = Reading(at, "volume.available", "bytes", volumeSource, u.available)
			v.Usage = Reading(at, "volume.usage", "%", volumeSource, u.percent)
		} else {
			if err == nil {
				err = errors.New("volume reported zero capacity")
			}
			v.Total = Missing[uint64](at, "volume.total", "bytes", volumeSource, err)
			v.Used = Missing[uint64](at, "volume.used", "bytes", volumeSource, err)
			v.Available = Missing[uint64](at, "volume.available", "bytes", volumeSource, err)
			v.Usage = Missing[float64](at, "volume.usage", "%", volumeSource, err)
		}
		result = append(result, v)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Mount < result[j].Mount })
	if len(result) == 0 {
		return result, errors.Join(partitionErr, errors.New("no mounted storage volumes found"))
	}
	return result, partitionErr
}

func (n *Native) readSensors(ctx context.Context, unit string) ([]Sensor, error) {
	n.sensorMu.Lock()
	defer n.sensorMu.Unlock()
	if time.Since(n.sensorAt) > 800*time.Millisecond {
		n.sensorCache, n.sensorErr = platformSensors(ctx, n.SensorFile)
		n.sensorAt = time.Now()
	}
	result := []Sensor{}
	for _, sensor := range n.sensorCache {
		if sensor.Reading.Unit == unit {
			result = append(result, sensor)
		}
	}
	if len(result) == 0 && n.sensorErr == nil {
		return result, fmt.Errorf("no %s sensors exposed", unit)
	}
	return result, n.sensorErr
}

func (n *Native) Temperatures(ctx context.Context) ([]Sensor, error) {
	return n.readSensors(ctx, "°C")
}

func (n *Native) Fans(ctx context.Context) ([]Sensor, error) {
	return n.readSensors(ctx, "RPM")
}
