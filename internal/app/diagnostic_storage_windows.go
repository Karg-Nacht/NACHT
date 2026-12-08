// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
	"nacht/internal/scan"
)

const (
	ioctlVolumeExtents         = 0x560000
	fsctlVolumeDirty           = 0x90078
	ioctlStorageProperty       = 0x2d1400
	ioctlStorageDiskNumber     = 0x2d1080
	ioctlStoragePredictFailure = 0x2d1100
)

var diskInterfaceClass = windows.GUID{Data1: 0x53f56307, Data2: 0xb6bf, Data3: 0x11d0, Data4: [8]byte{0x94, 0xf2, 0, 0xa0, 0xc9, 0x1e, 0xfb, 0x8b}}

func localDeviceHandle(path string) (windows.Handle, error) { return openLocalDevice(path, 0) }

func openLocalDevice(path string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(name, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
}

func storageControl(ctx context.Context, handle windows.Handle, code uint32, in, out []byte) (int, error) {
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(event)
	var input *byte
	if len(in) > 0 {
		input = &in[0]
	}
	operation := windows.Overlapped{HEvent: event}
	defer func() {
		runtime.KeepAlive(in)
		runtime.KeepAlive(out)
	}()
	var count uint32
	err = windows.DeviceIoControl(handle, code, input, uint32(len(in)), &out[0], uint32(len(out)), &count, &operation)
	if errors.Is(err, windows.ERROR_IO_PENDING) {
		for {
			if ctx.Err() != nil {
				windows.CancelIoEx(handle, &operation)
				windows.GetOverlappedResult(handle, &operation, &count, true)
				return 0, ctx.Err()
			}
			state, waitErr := windows.WaitForSingleObject(event, 25)
			if state == windows.WAIT_OBJECT_0 && waitErr == nil {
				err = windows.GetOverlappedResult(handle, &operation, &count, false)
				break
			}
			if waitErr != nil {
				windows.CancelIoEx(handle, &operation)
				windows.GetOverlappedResult(handle, &operation, &count, true)
				return 0, waitErr
			}
		}
	}
	if err != nil {
		return 0, err
	}
	if int(count) > len(out) {
		return 0, evidence.Malformed
	}
	return int(count), nil
}

type volumeExtent struct {
	disk          uint32
	start, length uint64
}

func volumeExtents(raw []byte) ([]volumeExtent, error) {
	if len(raw) < 8 {
		return nil, evidence.Malformed
	}
	le := binary.LittleEndian
	n := int(le.Uint32(raw))
	if n == 0 || n > (len(raw)-8)/24 {
		return nil, evidence.Malformed
	}
	values := make([]volumeExtent, n)
	for i := range values {
		entry := raw[8+i*24:]
		values[i] = volumeExtent{le.Uint32(entry), le.Uint64(entry[8:]), le.Uint64(entry[16:])}
		if values[i].length == 0 {
			return values[:i], evidence.Malformed
		}
	}
	return values, nil
}

func (a *App) scanNativeFilesystem(ctx context.Context) scan.Result {
	var diagnostics scan.Result
	for _, source := range diagnosticSources {
		if source.id == "PV17" {
			a.collectDiagnostics(ctx, &diagnostics, []diagnosticSource{source})
			break
		}
	}
	rows := []driveStatus{}
	readable := 0
	dirty := false
	for _, data := range diagnostics.Intelligence.Diagnostics {
		for _, row := range data.Rows {
			if row.Values["kind"] != "volume" {
				continue
			}
			drive := driveStatus{Volume: row.Entity}
			if raw, ok := row.Values["filesystem_dirty"]; ok {
				state := raw == "true"
				drive.Dirty = &state
				readable++
				dirty = dirty || state
			} else {
				drive.Error = string(row.Missing["filesystem_dirty"])
			}
			rows = append(rows, drive)
		}
	}
	res := inventory(rows, fmt.Sprintf("%d of %d enumerated volumes reported a dirty flag", readable, len(rows)), ctx.Err())
	if dirty && res.Status == scan.Info {
		res.Status = scan.Warning
	}
	if readable < len(rows) && res.Status == scan.Info {
		res.Status, res.Missing = scan.Unavailable, evidence.Partial
	}
	if len(rows) == 0 && len(diagnostics.Intelligence.Diagnostics) > 0 && !diagnostics.Intelligence.Diagnostics[0].Complete {
		res.Status, res.Missing = scan.Unavailable, diagnostics.Intelligence.Diagnostics[0].Reason
	}
	res.Attempts = diagnostics.Attempts
	return res
}

func collectStorage(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	rows := []evidence.DiagnosticRow{}
	err := eachVolume(ctx, func(name string) error {
		work, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		volume := strings.TrimRight(name, "\\")
		row := factRow(volume)
		fact(row, "kind", "volume")
		nativeName := windows.StringToUTF16Ptr(name)
		letters, mountErr := volumeDriveLetters(nativeName)
		if mountErr == nil {
			fact(row, "drive_letters", strings.Join(letters, " "))
		} else {
			row.Missing["drive_letters"] = storageReason(mountErr)
		}
		var filesystem [32]uint16
		err := windows.GetVolumeInformation(nativeName, nil, 0, nil, nil, nil, &filesystem[0], uint32(len(filesystem)))
		fs := windows.UTF16ToString(filesystem[:])
		if err != nil {
			row.Missing["filesystem"] = diagnosticMissing(err)
		} else {
			textFact(row, "filesystem", fs, evidence.Unknown)
		}
		handle, err := localDeviceHandle(volume)
		if err != nil {
			row.Reason, row.Native = diagnosticMissing(err), windowsErrorCode(err)
			row.Missing["volume_extents"], row.Missing["filesystem_dirty"] = row.Reason, row.Reason
			rows = append(rows, row)
			return nil
		}
		defer windows.CloseHandle(handle)
		buf := make([]byte, 8+32*24)
		length, err := storageControl(work, handle, ioctlVolumeExtents, nil, buf)
		var extents []volumeExtent
		if err == nil {
			extents, err = volumeExtents(buf[:length])
		}
		if err != nil {
			row.Missing["volume_extents"] = storageReason(err)
		} else {
			fact(row, "extent_count", len(extents))
		}
		switch {
		case fs == "":
			row.Missing["filesystem_dirty"] = evidence.Unknown
		case !strings.EqualFold(fs, "NTFS"):
			row.Missing["filesystem_dirty"] = evidence.Unsupported
		default:
			dirty, dirtyErr := readVolumeDirty(work, volume)
			if dirtyErr != nil {
				row.Missing["filesystem_dirty"] = storageReason(dirtyErr)
				row.Native = windowsErrorCode(dirtyErr)
			} else {
				fact(row, "filesystem_dirty", dirty)
			}
		}
		if len(rows)+len(extents)+1 > 768 {
			return evidence.Budget
		}
		rows = append(rows, row)
		for index, extent := range extents {
			edge := factRow(fmt.Sprintf("%s/%d", volume, index))
			fact(edge, "kind", "volume_extent")
			fact(edge, "volume_guid", volume)
			fact(edge, "disk_number", extent.disk)
			fact(edge, "offset_bytes", extent.start)
			fact(edge, "length_bytes", extent.length)
			rows = append(rows, edge)
		}
		publishDiagnostic(ctx, rows)
		return nil
	})
	diskErr := eachDisk(ctx, func(path, instance string, index int) {
		work, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		row := factRow(fmt.Sprintf("disk-interface-%d", index))
		fact(row, "kind", "disk")
		if instance != "" {
			row.DeviceInstance = strings.ToUpper(instance)
			fact(row, "device_node", privateIdentity("device", instance))
		} else {
			row.Missing["device_node"] = evidence.Unknown
		}
		err := readDiskStorage(work, path, &row)
		if err != nil {
			row.Reason, row.Native = storageReason(err), windowsErrorCode(err)
		}
		rows = append(rows, row)
		publishDiagnostic(ctx, rows)
	})
	return rows, errors.Join(err, diskErr)
}

func readVolumeDirty(ctx context.Context, volume string) (bool, error) {
	handle, err := openLocalDevice(volume, windows.GENERIC_READ)
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(handle)
	var raw [4]byte
	n, err := storageControl(ctx, handle, fsctlVolumeDirty, nil, raw[:])
	if err != nil {
		return false, err
	}
	if n != 4 {
		return false, evidence.Malformed
	}
	return binary.LittleEndian.Uint32(raw[:])&1 != 0, nil
}

func storageReason(err error) evidence.Reason {
	switch {
	case errors.Is(err, windows.ERROR_MORE_DATA), errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER):
		return evidence.Budget
	case errors.Is(err, windows.ERROR_INVALID_FUNCTION), errors.Is(err, windows.ERROR_INVALID_PARAMETER):
		return evidence.Unsupported
	case errors.Is(err, windows.ERROR_NOT_READY), errors.Is(err, windows.ERROR_DEVICE_NOT_CONNECTED):
		return evidence.Transient
	}
	return diagnosticMissing(err)
}

func volumeDriveLetters(volume *uint16) ([]string, error) {
	var raw [2048]uint16
	var n uint32
	if err := windows.GetVolumePathNamesForVolumeName(volume, &raw[0], uint32(len(raw)), &n); err != nil {
		return nil, err
	}
	if n > uint32(len(raw)) {
		return nil, evidence.Malformed
	}
	var letters []string
	start := 0
	for i, word := range raw[:n] {
		if word != 0 {
			continue
		}
		if start == i {
			break
		}
		if i-start == 3 && raw[start+1] == ':' && raw[start+2] == '\\' {
			letter := raw[start]
			if letter >= 'A' && letter <= 'Z' {
				letters = append(letters, string(rune(letter))+":")
			}
		}
		start = i + 1
	}
	return letters, nil
}

func eachVolume(ctx context.Context, visit func(string) error) error {
	var path [64]uint16
	handle, err := windows.FindFirstVolume(&path[0], uint32(len(path)))
	if err != nil {
		return err
	}
	defer windows.FindVolumeClose(handle)
	for i := 0; i < 64; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := windows.UTF16ToString(path[:])
		if !strings.HasPrefix(name, `\\?\Volume{`) || !strings.HasSuffix(name, `}\`) {
			return evidence.Malformed
		}
		if err := visit(name); err != nil {
			return err
		}
		err = windows.FindNextVolume(handle, &path[0], uint32(len(path)))
		if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return evidence.Budget
}

type diskInterfaceData struct {
	size     uint32
	class    windows.GUID
	flags    uint32
	reserved uintptr
}
type diskDeviceData struct {
	size     uint32
	class    windows.GUID
	instance uint32
	reserved uintptr
}

func eachDisk(ctx context.Context, visit func(string, string, int)) error {
	return eachDeviceInterface(ctx, &diskInterfaceClass, 32, visit)
}

func eachDeviceInterface(ctx context.Context, class *windows.GUID, limit int, visit func(string, string, int)) error {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return evidence.Unsupported
	}
	set, err := windows.SetupDiGetClassDevsEx(class, "", 0, windows.DIGCF_PRESENT|windows.DIGCF_DEVICEINTERFACE, 0, "")
	if err != nil {
		return err
	}
	defer set.Close()
	enum := deviceSetup.NewProc("SetupDiEnumDeviceInterfaces")
	detail := deviceSetup.NewProc("SetupDiGetDeviceInterfaceDetailW")
	for i := 0; i < limit; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var item diskInterfaceData
		item.size = uint32(unsafe.Sizeof(item))
		ok, _, err := enum.Call(uintptr(set), 0, uintptr(unsafe.Pointer(class)), uintptr(i), uintptr(unsafe.Pointer(&item)))
		if ok == 0 {
			if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
				return nil
			}
			return err
		}
		var path [2048]uint16
		path[0] = 8
		var node diskDeviceData
		node.size = uint32(unsafe.Sizeof(node))
		ok, _, err = detail.Call(uintptr(set), uintptr(unsafe.Pointer(&item)), uintptr(unsafe.Pointer(&path[0])),
			uintptr(len(path)*2), 0, uintptr(unsafe.Pointer(&node)))
		if ok == 0 {
			return err
		}
		instance, _ := pnpInstance(set, (*windows.DevInfoData)(unsafe.Pointer(&node)))
		visit(windows.UTF16ToString(path[2:]), instance, i)
	}
	return evidence.Budget
}

func readDiskStorage(ctx context.Context, path string, disk *evidence.DiagnosticRow) error {
	row := *disk
	handle, err := localDeviceHandle(path)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	le := binary.LittleEndian
	var number [12]byte
	n, err := storageControl(ctx, handle, ioctlStorageDiskNumber, nil, number[:])
	if err != nil {
		row.Missing["disk_number"] = storageReason(err)
	} else if n < 12 {
		row.Missing["disk_number"] = evidence.Malformed
	} else {
		fact(row, "disk_number", le.Uint32(number[4:]))
	}
	var query [12]byte
	desc := make([]byte, 4096)
	n, err = storageControl(ctx, handle, ioctlStorageProperty, query[:], desc)
	if err != nil {
		return err
	}
	if n < 36 || int(le.Uint32(desc[4:])) > n {
		return evidence.Malformed
	}
	bus := le.Uint32(desc[28:])
	fact(row, "bus_type", map[uint32]string{1: "SCSI", 3: "ATA", 7: "USB", 8: "RAID", 10: "SAS", 11: "SATA", 14: "virtual", 15: "file_backed_virtual", 16: "storage_spaces", 17: "NVMe", 19: "UFS"}[bus])
	fact(row, "bus_type_code", bus)
	for i, field := range []string{"vendor", "model", "revision"} {
		at := int(le.Uint32(desc[12+i*4:]))
		if at >= 36 && at < n {
			value, _, _ := strings.Cut(string(desc[at:n]), "\x00")
			textFact(row, field, value, evidence.Unknown)
		}
	}
	if serialAt := int(le.Uint32(desc[24:])); serialAt >= 36 && serialAt < n {
		value, _, terminated := strings.Cut(string(desc[serialAt:n]), "\x00")
		if serial := strings.TrimSpace(value); terminated && serial != "" && len(serial) <= 128 {
			disk.StorageIdentity = row.Values["bus_type_code"] + "/" + row.Values["model"] + "/" + serial
		}
	}
	if bus != 17 {
		row.Missing["nvme_health_log"] = evidence.NotApplicable
		if bus == 3 || bus == 11 {
			return readSMARTPrediction(ctx, handle, row)
		}
		row.Missing["smart_predict_failure"] = evidence.Unsupported
		return nil
	}
	health, healthErr := readNVMeHealth(ctx, handle)
	if healthErr == nil {
		healthErr = decodeNVMeHealth(health, row)
	}
	if healthErr != nil {
		row.Missing["nvme_health_log"] = storageReason(healthErr)
	}
	controller, idErr := queryNVMeProperty(ctx, handle, 1, 1, 4096)
	if idErr == nil && len(controller) >= 84 {
		fact(row, "controller_vendor_id", fmt.Sprintf("%04x", le.Uint16(controller)))
		textFact(row, "controller_firmware", strings.Trim(string(controller[64:72]), " \x00"), evidence.Unknown)
		decodeNVMeTemperatureThresholds(controller, row)
		version := le.Uint32(controller[80:84])
		if version != 0 {
			fact(row, "nvme_version", fmt.Sprintf("%d.%d.%d", version>>16, version>>8&0xff, version&0xff))
		}
	} else if idErr != nil {
		row.Missing["nvme_identify_controller"] = storageReason(idErr)
	}
	return healthErr
}

func readSMARTPrediction(ctx context.Context, handle windows.Handle, row evidence.DiagnosticRow) error {
	var value [516]byte
	n, err := storageControl(ctx, handle, ioctlStoragePredictFailure, nil, value[:])
	if err == nil {
		err = decodeSMARTPrediction(value[:n], row)
	}
	if err != nil {
		row.Missing["smart_predict_failure"] = storageReason(err)
	}
	return err
}

func decodeSMARTPrediction(data []byte, row evidence.DiagnosticRow) error {
	if len(data) < 516 {
		return evidence.Malformed
	}
	// The remaining 512 bytes are vendor-specific and have no common mapping.
	fact(row, "smart_predict_failure", binary.LittleEndian.Uint32(data) != 0)
	return nil
}

func decodeNVMeTemperatureThresholds(controller []byte, row evidence.DiagnosticRow) {
	for _, field := range []struct {
		name   string
		offset int
	}{
		{"warning_temperature_kelvin", 266},
		{"critical_temperature_kelvin", 268},
	} {
		if len(controller) < field.offset+2 {
			row.Missing[field.name] = evidence.Malformed
			continue
		}
		value := binary.LittleEndian.Uint16(controller[field.offset:])
		if value == 0 {
			row.Missing[field.name] = evidence.Unknown
		} else {
			fact(row, field.name, value)
		}
	}
}

func readNVMeHealth(ctx context.Context, handle windows.Handle) ([]byte, error) {
	return queryNVMeProperty(ctx, handle, 2, 2, 512)
}

func queryNVMeProperty(ctx context.Context, handle windows.Handle, dataType, requestValue, minLength uint32) ([]byte, error) {
	var request [48]byte
	le := binary.LittleEndian
	for i, v := range []uint32{49, 0, 3, dataType, requestValue, 0, 40, minLength} {
		le.PutUint32(request[4*i:], v)
	}
	result := make([]byte, 48+int(minLength))
	n, err := storageControl(ctx, handle, ioctlStorageProperty, request[:], result)
	if err != nil {
		return nil, err
	}
	if n < 48 || le.Uint32(result) != 48 || le.Uint32(result[4:]) != 48 ||
		le.Uint32(result[8:]) != 3 || le.Uint32(result[12:]) != dataType {
		return nil, evidence.Malformed
	}
	offset, length := uint64(le.Uint32(result[24:]))+8, uint64(le.Uint32(result[28:]))
	if offset < 48 || length < uint64(minLength) || offset+length > uint64(n) {
		return nil, evidence.Malformed
	}
	return result[offset : offset+length], nil
}

func decodeNVMeHealth(data []byte, row evidence.DiagnosticRow) error {
	if len(data) < 512 {
		return evidence.Malformed
	}
	fact(row, "nvme_critical_warning_bits", fmt.Sprintf("0x%02x", data[0]))
	temperature := binary.LittleEndian.Uint16(data[1:])
	if temperature == 0 {
		row.Missing["temperature_kelvin"] = evidence.Unknown
	} else {
		fact(row, "temperature_kelvin", temperature)
	}
	for i, name := range []string{"available_spare_percent", "available_spare_threshold_percent"} {
		if data[3+i] > 100 {
			row.Missing[name] = evidence.Malformed
		} else {
			fact(row, name, data[3+i])
		}
	}
	fact(row, "percentage_used", data[5])
	for offset, field := range map[int]string{32: "data_units_read_512000_bytes", 48: "data_units_written_512000_bytes", 64: "host_reads", 80: "host_writes", 96: "controller_busy_minutes", 112: "power_cycles", 128: "power_on_hours", 144: "unsafe_shutdowns", 160: "media_errors", 176: "error_information_entries"} {
		var number [16]byte
		for i := range number {
			number[15-i] = data[offset+i]
		}
		fact(row, field, new(big.Int).SetBytes(number[:]).String())
	}
	return nil
}
