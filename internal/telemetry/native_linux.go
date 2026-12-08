// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
)

func platformSwap(ctx context.Context) (*mem.SwapMemoryStat, error) {
	return mem.SwapMemoryWithContext(ctx)
}

func nvidiaPaths() []string { return []string{"/usr/bin/nvidia-smi", "/bin/nvidia-smi"} }

func readText(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}

func platformFrequency(ctx context.Context) (float64, float64) {
	policies, _ := filepath.Glob("/sys/devices/system/cpu/cpufreq/policy*")
	var sum, maximum float64
	var count int
	for _, path := range policies {
		if ctx.Err() != nil {
			break
		}
		if khz, err := strconv.ParseFloat(readText(filepath.Join(path, "scaling_cur_freq")), 64); err == nil && khz > 0 {
			sum += khz
			count++
		}
		if khz, err := strconv.ParseFloat(readText(filepath.Join(path, "cpuinfo_max_freq")), 64); err == nil {
			maximum = max(maximum, khz)
		}
	}
	if count == 0 {
		return 0, maximum / 1000
	}
	return sum / float64(count) / 1000, maximum / 1000
}

func (n *Native) packagePower(ctx context.Context) (float64, bool) {
	var paths []string
	for _, driver := range []string{"intel-rapl", "amd-rapl", "intel-rapl-mmio"} {
		paths, _ = filepath.Glob("/sys/class/powercap/" + driver + ":[0-9]*")
		if len(paths) > 0 {
			break
		}
	}
	latest := map[string]energySample{}
	var watts float64
	var available bool
	for _, path := range paths {
		if ctx.Err() != nil {
			break
		}
		if strings.Count(filepath.Base(path), ":") != 1 || !strings.HasPrefix(readText(filepath.Join(path, "name")), "package-") {
			continue
		}
		value, err := strconv.ParseUint(readText(filepath.Join(path, "energy_uj")), 10, 64)
		if err != nil {
			continue
		}
		now := time.Now()
		latest[path] = energySample{now, value}
		old, found := n.energy[path]
		if !found || now.Sub(old.at) > 30*time.Second {
			continue
		}
		elapsed := now.Sub(old.at).Seconds()
		if elapsed <= 0 {
			continue
		}
		var delta uint64
		if value >= old.microjoules {
			delta = value - old.microjoules
		} else {
			top, err := strconv.ParseUint(readText(filepath.Join(path, "max_energy_range_uj")), 10, 64)
			if err != nil || top < old.microjoules || top < value {
				continue
			}
			delta = top - old.microjoules + value
		}
		watts += float64(delta) / elapsed / 1e6
		available = true
	}
	n.energy = latest
	return watts, available
}

const volumeSource = "gopsutil"

func platformPartitions(ctx context.Context) ([]partition, error) {
	mounts, err := disk.PartitionsWithContext(ctx, false)
	result := make([]partition, 0, len(mounts))
	for _, mount := range mounts {
		result = append(result, partition{device: mount.Device, mount: mount.Mountpoint, filesystem: mount.Fstype})
	}
	return result, err
}

func platformVolumeStats(ctx context.Context, path string) (volumeStats, error) {
	info, err := disk.UsageWithContext(ctx, path)
	if err != nil {
		return volumeStats{}, err
	}
	return volumeStats{info.Total, info.Used, info.Free, info.UsedPercent}, nil
}

func physicalDevice(p partition) string {
	device := p.device
	if !strings.HasPrefix(device, "/dev/") {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(device)
	if err != nil {
		return ""
	}
	return strings.Join(blockDevices(filepath.Base(resolved), map[string]bool{}), ", ")
}

func blockDevices(name string, seen map[string]bool) []string {
	if seen[name] {
		return nil
	}
	seen[name] = true
	path := filepath.Join("/sys/class/block", name)
	if parents, _ := filepath.Glob(filepath.Join(path, "slaves", "*")); len(parents) > 0 {
		var result []string
		for _, parent := range parents {
			result = append(result, blockDevices(filepath.Base(parent), seen)...)
		}
		return result
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || strings.Contains(resolved, "/virtual/") {
		return nil
	}
	if readText(filepath.Join(path, "partition")) != "" {
		name = filepath.Base(filepath.Dir(resolved))
	}
	return []string{"/dev/" + name}
}

func platformSensors(ctx context.Context, _ string) ([]Sensor, error) {
	result := []Sensor{}
	at := time.Now()
	dirs, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	seen := map[string]bool{}
	temperatureAvailable := false
	for _, dir := range dirs {
		name := readText(filepath.Join(dir, "name"))
		for _, spec := range []struct {
			pattern, unit string
			scale         float64
		}{{"temp*_input", "°C", 1000}, {"fan*_input", "RPM", 1}} {
			paths, _ := filepath.Glob(filepath.Join(dir, spec.pattern))
			for _, path := range paths {
				if err := ctx.Err(); err != nil {
					return result, err
				}
				id, err := filepath.EvalSymlinks(path)
				if err != nil || seen[id] {
					continue
				}
				seen[id] = true
				stem := strings.TrimSuffix(filepath.Base(path), "_input")
				label := readText(filepath.Join(dir, stem+"_label"))
				if label == "" {
					label = stem
				}
				label = strings.TrimSpace(name + " " + label)
				value, err := strconv.ParseInt(readText(path), 10, 64)
				m := Missing[float64](at, stem, spec.unit, "hwmon", err)
				if err == nil {
					m = Reading(at, stem, spec.unit, "hwmon", float64(value)/spec.scale)
					temperatureAvailable = temperatureAvailable || spec.unit == "°C"
				}
				result = append(result, Sensor{ID: id, Label: label, Reading: m})
			}
		}
	}
	if !temperatureAvailable {
		fallback, err := sensors.TemperaturesWithContext(ctx)
		for _, sensor := range fallback {
			id := "gopsutil:" + sensor.SensorKey
			if seen[id] {
				continue
			}
			seen[id] = true
			result = append(result, Sensor{ID: id, Label: sensor.SensorKey,
				Reading: Reading(at, sensor.SensorKey, "°C", "gopsutil", sensor.Temperature)})
		}
		if len(result) == 0 {
			return result, errors.Join(err, errors.New("no hardware sensors exposed"))
		}
	}
	return result, nil
}
