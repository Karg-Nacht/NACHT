// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"errors"

	"nacht/internal/core"
	"nacht/internal/telemetry"
)

func (a *App) snapshotGPUs() ([]telemetry.GPU, string) {
	values := []telemetry.GPU{}
	byProvider := map[string]map[string]telemetry.GPU{}
	seen := map[string]bool{}
	var issues []error
	r := a.Registry()
	for _, id := range a.gpuIDs {
		data, err := r.Data(id)
		if err != nil {
			issues = append(issues, err)
		}
		gpus, _ := data.([]telemetry.GPU)
		byProvider[id] = make(map[string]telemetry.GPU, len(gpus))
		for _, gpu := range gpus {
			byProvider[id][gpu.ID] = gpu
			if !seen[gpu.ID] {
				values = append(values, gpu)
				seen[gpu.ID] = true
			}
		}
	}
	if len(a.gpuIDs) == 0 {
		return values, "no GPU providers enabled"
	}
	if len(values) == 0 {
		if err := errors.Join(issues...); err != nil {
			return values, err.Error()
		}
		return values, "waiting for GPU telemetry"
	}
	preferences := a.Settings.Preferences()
	if len(byProvider) == 1 && len(preferences) == 0 {
		if err := errors.Join(issues...); err != nil {
			return values, err.Error()
		}
		return values, ""
	}
	selections := r.Capabilities()
	for i, g := range values {
		for _, choice := range selections {
			if choice.Category != "gpu" || choice.ID == "gpu.identification" {
				continue
			}
			source, ok := byProvider[choice.Selected][g.ID]
			value := &values[i]
			switch choice.ID {
			case "gpu.utilization":
				value.Usage = chosenMetric(g.Usage, source.Usage, choice, ok)
			case "gpu.temperature":
				value.Temperature = chosenMetric(g.Temperature, source.Temperature, choice, ok)
			case "gpu.vram":
				value.VRAMTotal = chosenMetric(g.VRAMTotal, source.VRAMTotal, choice, ok)
				value.VRAMUsed = chosenMetric(g.VRAMUsed, source.VRAMUsed, choice, ok)
				value.VRAMFree = chosenMetric(g.VRAMFree, source.VRAMFree, choice, ok)
			case "gpu.frequency":
				value.CoreClock = chosenMetric(g.CoreClock, source.CoreClock, choice, ok)
				value.MemoryClock = chosenMetric(g.MemoryClock, source.MemoryClock, choice, ok)
			case "gpu.fan_speed":
				value.Fan = chosenMetric(g.Fan, source.Fan, choice, ok)
			case "gpu.power":
				value.Power = chosenMetric(g.Power, source.Power, choice, ok)
			}
		}
	}
	if err := errors.Join(issues...); err != nil {
		return values, err.Error()
	}
	return values, ""
}

func chosenMetric[T uint64 | float64](original, selected telemetry.Metric[T], choice core.Assessment, sameDevice bool) telemetry.Metric[T] {
	if sameDevice {
		return selected
	}
	if choice.Selected == "" && choice.Preferred == "" && original.Value == nil {
		return original
	}
	reason := choice.Reason
	if reason == "" {
		reason = "selected provider did not report this GPU"
	}
	return telemetry.Missing[T](original.CollectedAt, original.Name, original.Unit, choice.Selected, errors.New(reason))
}
