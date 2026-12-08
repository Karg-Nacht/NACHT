// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/shirou/gopsutil/v4/mem"
	"golang.org/x/sys/windows"
)

func nvidiaPaths() []string {
	var result []string
	if path, err := windows.GetSystemDirectory(); err == nil {
		result = append(result, filepath.Join(path, "nvidia-smi.exe"))
	}
	if path, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0); err == nil {
		result = append(result, filepath.Join(path, "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe"))
	}
	return result
}

type pageFileInfo struct {
	size, reserved                   uint32
	totalPages, usedPages, peakPages uintptr
}

type pageFileTotals struct{ total, used uint64 }

var pageFileCallback = windows.NewCallback(func(totals *pageFileTotals, info *pageFileInfo, _ *uint16) uintptr {
	totals.total += uint64(info.totalPages)
	totals.used += uint64(info.usedPages)
	return 1
})

func platformSwap(ctx context.Context) (*mem.SwapMemoryStat, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	enum := windows.NewLazySystemDLL("psapi.dll").NewProc("EnumPageFilesW")
	if err := enum.Find(); err != nil {
		return nil, err
	}
	var totals pageFileTotals
	ok, _, err := enum.Call(pageFileCallback, uintptr(unsafe.Pointer(&totals)))
	runtime.KeepAlive(&totals)
	if ok == 0 {
		return nil, err
	}
	size := uint64(os.Getpagesize())
	value := &mem.SwapMemoryStat{Total: totals.total * size, Used: totals.used * size}
	if value.Total > 0 {
		value.UsedPercent = 100 * float64(value.Used) / float64(value.Total)
	}
	return value, nil
}

func (n *Native) packagePower(context.Context) (float64, bool) { return 0, false }

var processorPowerInformation = windows.NewLazySystemDLL("powrprof.dll").NewProc("CallNtPowerInformation")

func platformFrequency(ctx context.Context) (float64, float64) {
	if ctx.Err() != nil {
		return 0, 0
	}
	type processorPower struct {
		Number, MaxMHz, CurrentMHz, MHzLimit, MaxIdleState, CurrentIdleState uint32
	}
	count := windows.GetActiveProcessorCount(0xffff)
	if count == 0 || count > 4096 {
		return 0, 0
	}
	stats := make([]processorPower, count)
	query := processorPowerInformation
	if query.Find() != nil {
		return 0, 0
	}
	status, _, _ := query.Call(11, 0, 0, uintptr(unsafe.Pointer(&stats[0])), uintptr(len(stats))*unsafe.Sizeof(stats[0]))
	runtime.KeepAlive(stats)
	if status != 0 {
		return 0, 0
	}
	var sum, maximum, known uint64
	for _, cpu := range stats {
		maximum = max(maximum, uint64(cpu.MaxMHz))
		if cpu.CurrentMHz > 0 {
			sum += uint64(cpu.CurrentMHz)
			known++
		}
	}
	if known == 0 {
		return 0, float64(maximum)
	}
	return float64(sum) / float64(known), float64(maximum)
}

const volumeSource = "win32"

func platformVolumeStats(ctx context.Context, mount string) (volumeStats, error) {
	if err := ctx.Err(); err != nil {
		return volumeStats{}, err
	}
	path, err := windows.UTF16PtrFromString(mount)
	if err != nil {
		return volumeStats{}, err
	}
	var available, total uint64
	if err := windows.GetDiskFreeSpaceEx(path, &available, &total, nil); err != nil {
		return volumeStats{}, err
	}
	result := volumeStats{total: total, available: available}
	if total > 0 {
		result.used = total - min(total, available)
		result.percent = 100 * float64(result.used) / float64(total)
	}
	return result, nil
}

func multiString(buf []uint16) []string {
	result := []string{}
	start := 0
	for i, value := range buf {
		if value != 0 {
			continue
		}
		if i == start {
			break
		}
		result = append(result, windows.UTF16ToString(buf[start:i]))
		start = i + 1
	}
	return result
}

func platformPartitions(ctx context.Context) ([]partition, error) {
	result := []partition{}
	mountIDs := map[string]string{}
	volume := make([]uint16, windows.MAX_PATH+1)
	handle, enumErr := windows.FindFirstVolume(&volume[0], uint32(len(volume)))
	var issues []error
	if enumErr == nil {
		defer windows.FindVolumeClose(handle)
		for {
			if err := ctx.Err(); err != nil {
				return result, err
			}
			mounts := make([]uint16, 512)
			var needed uint32
			err := windows.GetVolumePathNamesForVolumeName(&volume[0], &mounts[0], uint32(len(mounts)), &needed)
			if errors.Is(err, windows.ERROR_MORE_DATA) && needed <= 65536 && needed > uint32(len(mounts)) {
				mounts = make([]uint16, needed)
				err = windows.GetVolumePathNamesForVolumeName(&volume[0], &mounts[0], uint32(len(mounts)), &needed)
			}
			if err == nil {
				for _, path := range multiString(mounts) {
					mountIDs[path] = windows.UTF16ToString(volume)
				}
			} else {
				issues = append(issues, fmt.Errorf("read volume mount paths: %w", err))
			}
			err = windows.FindNextVolume(handle, &volume[0], uint32(len(volume)))
			if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
				break
			}
			if err != nil {
				issues = append(issues, err)
				break
			}
		}
	} else {
		issues = append(issues, enumErr)
	}
	drives := make([]uint16, 128)
	if _, err := windows.GetLogicalDriveStrings(uint32(len(drives)), &drives[0]); err == nil {
		for _, path := range multiString(drives) {
			if _, found := mountIDs[path]; !found {
				mountIDs[path] = ""
			}
		}
	} else {
		issues = append(issues, err)
	}
	for path, mountID := range mountIDs {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		root, err := windows.UTF16PtrFromString(path)
		if err != nil {
			continue
		}
		label, fs := make([]uint16, windows.MAX_PATH+1), make([]uint16, windows.MAX_PATH+1)
		// Empty removable and optical drives have mount letters without a volume.
		err = windows.GetVolumeInformation(root, &label[0], uint32(len(label)), nil, nil, nil, &fs[0], uint32(len(fs)))
		if errors.Is(err, windows.ERROR_NOT_READY) || errors.Is(err, windows.ERROR_NO_MEDIA_IN_DRIVE) {
			continue
		}
		if err != nil {
			issues = append(issues, fmt.Errorf("%s volume information: %w", path, err))
		}
		name := windows.UTF16ToString(label)
		if name == "" {
			name = path
		}
		result = append(result, partition{device: name, mount: path, filesystem: windows.UTF16ToString(fs), nativeID: mountID})
	}
	return result, errors.Join(issues...)
}

func physicalDevice(p partition) string {
	mount := strings.TrimRight(p.nativeID, "\\")
	if mount == "" {
		return ""
	}
	path, err := windows.UTF16PtrFromString(mount)
	if err != nil {
		return ""
	}
	handle, err := windows.CreateFile(path, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle)
	var buffer [4096]byte
	var written uint32
	const queryDiskExtents = 0x00560000
	if err := windows.DeviceIoControl(handle, queryDiskExtents, nil, 0, &buffer[0], uint32(len(buffer)), &written, nil); err != nil || written < 8 {
		return ""
	}
	// VOLUME_DISK_EXTENTS has an aligned array of 24-byte DISK_EXTENT records on x64.
	count := int(binary.LittleEndian.Uint32(buffer[:4]))
	if count > (int(written)-8)/24 {
		return ""
	}
	seen := map[uint32]bool{}
	devices := []string{}
	for offset := 8; offset < 8+24*count; offset += 24 {
		number := binary.LittleEndian.Uint32(buffer[offset : offset+4])
		if !seen[number] {
			devices = append(devices, fmt.Sprintf("PhysicalDrive%d", number))
			seen[number] = true
		}
	}
	return strings.Join(devices, ", ")
}

func platformSensors(ctx context.Context, path string) ([]Sensor, error) {
	if path == "" {
		return nil, errors.New("no optional Windows sensor file configured")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("Windows sensor snapshot must be a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var data struct {
		Timestamp time.Time `json:"collected_at"`
		Sensors   []struct {
			ID    string   `json:"id"`
			Label string   `json:"label"`
			Unit  string   `json:"unit"`
			Value *float64 `json:"value"`
		} `json:"sensors"`
	}
	if err := json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&data); err != nil {
		return nil, err
	}
	age := time.Since(data.Timestamp)
	if age > 30*time.Second || age < -5*time.Second {
		return nil, errors.New("Windows sensor snapshot timestamp is outside the freshness window")
	}
	result := []Sensor{}
	seen := map[string]bool{}
	for _, value := range data.Sensors {
		if value.ID == "" || seen[value.ID] || (value.Unit != "°C" && value.Unit != "RPM") {
			continue
		}
		seen[value.ID] = true
		m := Missing[float64](data.Timestamp, value.ID, value.Unit, "windows_sensor_file", nil)
		if value.Value != nil && !math.IsNaN(*value.Value) && !math.IsInf(*value.Value, 0) {
			m = Reading(data.Timestamp, value.ID, value.Unit, "windows_sensor_file", *value.Value)
		}
		result = append(result, Sensor{ID: value.ID, Label: value.Label, Reading: m})
	}
	return result, nil
}
