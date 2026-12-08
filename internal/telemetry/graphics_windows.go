// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func Graphics(ctx context.Context) ([]GraphicsAdapter, error) {
	type displayDevice struct {
		Size        uint32
		Name        [32]uint16
		Description [128]uint16
		Flags       uint32
		ID          [128]uint16
		Key         [128]uint16
	}
	list := windows.NewLazySystemDLL("user32.dll").NewProc("EnumDisplayDevicesW")
	if err := list.Find(); err != nil {
		return nil, err
	}
	adapters := []GraphicsAdapter{}
	for index := uintptr(0); index < 256; index++ {
		if err := ctx.Err(); err != nil {
			return adapters, err
		}
		var d displayDevice
		d.Size = uint32(unsafe.Sizeof(d))
		ok, _, _ := list.Call(0, index, uintptr(unsafe.Pointer(&d)), 0)
		if ok == 0 {
			break
		}
		id := windows.UTF16ToString(d.ID[:])
		// Display mirroring and remote display sessions do not identify a physical adapter.
		if d.Flags&0x04000008 != 0 || !strings.HasPrefix(strings.ToUpper(id), "PCI\\") {
			continue
		}
		name := windows.UTF16ToString(d.Name[:])
		adapters = append(adapters, GraphicsAdapter{ID: name, DeviceID: id, Model: windows.UTF16ToString(d.Description[:])})
	}
	if len(adapters) == 0 {
		return adapters, errors.New("Windows exposed no PCI display adapters")
	}
	if len(adapters) >= 256 {
		return adapters, fmt.Errorf("display adapter enumeration reached its limit")
	}
	return adapters, nil
}
