// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func Graphics(ctx context.Context) ([]GraphicsAdapter, error) {
	const root = "/sys/bus/pci/devices"
	devices, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	adapters := []GraphicsAdapter{}
	var readErr error
	for _, device := range devices {
		if err := ctx.Err(); err != nil {
			return adapters, err
		}
		path := filepath.Join(root, device.Name())
		class, err := os.ReadFile(filepath.Join(path, "class"))
		if err != nil {
			readErr = err
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(string(class)), "0x03") {
			continue
		}
		vendor, vendorErr := os.ReadFile(filepath.Join(path, "vendor"))
		id, idErr := os.ReadFile(filepath.Join(path, "device"))
		code := strings.TrimSpace(string(vendor))
		manufacturer := map[string]string{"0x10de": "NVIDIA", "0x1002": "AMD", "0x8086": "Intel"}[code]
		deviceID := ""
		if vendorErr == nil && idErr == nil {
			deviceID = code + ":" + strings.TrimSpace(string(id))
		}
		adapters = append(adapters, GraphicsAdapter{ID: device.Name(), Manufacturer: manufacturer, DeviceID: deviceID})
	}
	if len(adapters) == 0 {
		return adapters, errors.Join(readErr, errors.New("PCI sysfs exposed no display-class devices"))
	}
	return adapters, readErr
}
