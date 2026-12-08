// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"time"

	"nacht/internal/control"
	"nacht/internal/telemetry"
)

const (
	OK          = "OK"
	Info        = "INFO"
	Warning     = "WARNING"
	Error       = "ERROR"
	Unavailable = "UNAVAILABLE"
)

type Check struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Evidence    string `json:"evidence"`
	Next        string `json:"next_step,omitempty"`
}

func (a *App) Checks(ctx context.Context, s telemetry.Snapshot) []Check {
	required := func(id, label, description, evidence, next string, present bool) Check {
		c := Check{Name: label, Status: OK, Description: description, Evidence: evidence}
		if !present {
			c.Status, c.Evidence, c.Next = Unavailable, s.Issues[id], next
			if c.Evidence == "" {
				c.Evidence = "No usable readings"
			}
		} else if detail := s.Issues[id]; detail != "" {
			c.Status, c.Evidence, c.Next = Warning, evidence+" · "+detail, next
		}
		return c
	}
	osCheck := Check{Name: "OS compatibility", Status: OK, Description: "Supported operating system and architecture", Evidence: runtime.GOOS + "/" + runtime.GOARCH}
	if (runtime.GOOS != "windows" && runtime.GOOS != "linux") || runtime.GOARCH != "amd64" {
		osCheck.Status, osCheck.Next = Unavailable, "Use a Windows or Linux x64 build."
	}
	mounted := 0
	for _, v := range s.Volumes {
		if v.Available.Value != nil {
			mounted++
		}
	}
	checks := []Check{
		osCheck,
		required("host", "System information", "Host and kernel identification", s.Host.Hostname+" · "+s.Host.Kernel, "Check access to OS information APIs.", s.Host.Hostname != ""),
		required("cpu", "CPU metrics", "Processor utilization counters", fmt.Sprintf("%d logical CPUs reporting", len(s.CPU.PerCore)), "Check access to CPU performance counters.", s.CPU.Usage.Value != nil),
		required("memory", "Memory metrics", "Physical memory and swap/pagefile counters", "Physical memory counters responding", "Check access to memory performance counters.", s.Memory.Total.Value != nil),
		required("storage", "Storage availability", "Mounted volume capacity", fmt.Sprintf("%d of %d volumes readable", mounted, len(s.Volumes)), "Check the mount and volume permissions.", mounted > 0),
	}
	threshold := a.Settings.Diagnostics.LowDiskWarningPercent
	for _, v := range s.Volumes {
		if v.Total.Value == nil || v.Available.Value == nil || *v.Total.Value == 0 {
			checks = append(checks, Check{"Disk space " + v.Mount, Unavailable, "Volume capacity", v.Available.Error, "Check the mount and volume permissions."})
			continue
		}
		free := 100 * float64(*v.Available.Value) / float64(*v.Total.Value)
		c := Check{"Disk space " + v.Mount, OK, "Available storage capacity", fmt.Sprintf("%.1f%% available", free), ""}
		if free < threshold {
			c.Status, c.Next = Warning, "Review the volume's files and available capacity."
		}
		checks = append(checks, c)
	}
	for _, group := range []struct{ id, label, unit string }{{"temperatures", "Temperature sensors", "°C"}, {"fans", "Fan sensors", "RPM"}} {
		found := 0
		for _, sensor := range s.Sensors {
			if sensor.Reading.Unit == group.unit && sensor.Reading.Value != nil {
				found++
			}
		}
		checks = append(checks, required(group.id, group.label, "Hardware readings exposed by the platform", fmt.Sprintf("%d sensors reporting", found), "", found > 0))
	}
	checks = append(checks, required("gpu", "GPU telemetry", "NVIDIA driver and provider", fmt.Sprintf("%d GPUs reporting", len(s.GPUs)), "If this machine uses NVIDIA, check its driver and nvidia-smi.", len(s.GPUs) > 0))
	for _, provider := range a.Providers.GPUs {
		cap := provider.Capability()
		if !a.Settings.Monitoring.GPU.Enabled || a.nativeDiscovery && !a.Settings.Monitoring.GPU.NvidiaSMI {
			break
		}
		c := Check{cap.Source, OK, "GPU utility availability", "Provider executable found", ""}
		if cap.Err != nil {
			c.Status, c.Evidence = Unavailable, cap.Err.Error()
		}
		checks = append(checks, c)
	}
	checks = append(checks, Check{"Permissions", Info, "Current privilege context", a.Control.Platform.Permission(), ""})
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	service := Check{"Service manager", OK, "Native service manager availability", "Service manager connection available", ""}
	if err := a.Control.Platform.ServiceCapability(ctx); err != nil {
		service.Status, service.Evidence = Error, err.Error()
		if errors.Is(err, control.ErrUnsupported) {
			service.Status = Unavailable
		} else if errors.Is(err, control.ErrPermission) {
			service.Status = Warning
		}
	}
	checks = append(append(checks, service), a.resourceFindings()...)
	return append(checks, providerChecks(a.Registry().Providers())...)
}

func SortVolumes(values []telemetry.Volume) []telemetry.Volume {
	volumes := append(make([]telemetry.Volume, 0, len(values)), values...)
	sort.SliceStable(volumes, func(i, j int) bool {
		a, b := volumes[i].Usage.Value, volumes[j].Usage.Value
		return a != nil && (b == nil || *a > *b)
	})
	return volumes
}
