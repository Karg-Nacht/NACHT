// SPDX-License-Identifier: GPL-3.0-only

package processes

import (
	"context"
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

const ProcessIdentitySource = "win32-process-instance"
const BootIdentitySource = "NtQuerySystemInformation.SystemBootEnvironmentInformation"

func BootIdentifier() (string, error) {
	// SystemBootEnvironmentInformation (class 90). Only the leading GUID
	// is used. Treat an unsupported layout or a zero GUID as unavailable.
	var raw struct {
		Identifier   windows.GUID
		FirmwareType uint32
		Reserved     uint32
		BootFlags    uint64
	}
	var used uint32
	err := windows.NtQuerySystemInformation(90, unsafe.Pointer(&raw), uint32(unsafe.Sizeof(raw)), &used)
	if err != nil {
		return "", err
	}
	if used != uint32(unsafe.Sizeof(raw)) || raw.Identifier == (windows.GUID{}) {
		return "", evidence.Unsupported
	}
	return raw.Identifier.String(), nil
}

func identityReason(err error) evidence.Reason {
	switch {
	case errors.Is(err, windows.ERROR_ACCESS_DENIED), errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD):
		return evidence.Restricted
	case errors.Is(err, windows.ERROR_INVALID_PARAMETER), errors.Is(err, windows.ERROR_NOT_FOUND):
		return evidence.ObjectAbsent
	default:
		if reason := evidence.FromError(err); reason != evidence.Unknown {
			return reason
		}
		return evidence.Transient
	}
}

func ObserveIdentity(ctx context.Context, pid uint32, boot string) evidence.ProcessObservation {
	if boot == "" && pid != 0 && ctx.Err() == nil {
		return evidence.ProcessObservation{PID: pid, Observed: time.Now().UTC(), Reason: evidence.Unsupported}
	}
	row, _ := observeProcess(ctx, pid, boot, nil)
	return row
}

// InspectExecutable reads only the fields needed by executable inventory.
// The expected millisecond value is the legacy inventory's creation time.
// Network attachment uses the full-precision identity returned from this handle.
func InspectExecutable(ctx context.Context, pid uint32, expected time.Time, boot string) (string, *int32, *evidence.ProcessIdentity) {
	var path string
	var parent *int32
	row, created := observeProcess(ctx, pid, boot, func(handle windows.Handle, started time.Time) {
		if started.UnixMilli() != expected.UnixMilli() {
			return
		}
		var small [windows.MAX_PATH]uint16
		size := uint32(len(small))
		err := windows.QueryFullProcessImageName(handle, 0, &small[0], &size)
		if err == nil && size < uint32(len(small)) {
			path = windows.UTF16ToString(small[:size])
		} else if errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
			long := make([]uint16, 32768)
			size = uint32(len(long))
			if windows.QueryFullProcessImageName(handle, 0, &long[0], &size) == nil && size < uint32(len(long)) {
				path = windows.UTF16ToString(long[:size])
			}
		}
		var info windows.PROCESS_BASIC_INFORMATION
		n := uint32(unsafe.Sizeof(info))
		if windows.NtQueryInformationProcess(handle, windows.ProcessBasicInformation, unsafe.Pointer(&info), n, nil) == nil {
			value := int32(info.InheritedFromUniqueProcessId)
			parent = &value
		}
	})
	if row.Reason.Valid() || created.IsZero() || created.UnixMilli() != expected.UnixMilli() {
		return "", nil, nil
	}
	return path, parent, row.Identity
}

var getProcessHandleCount = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessHandleCount")

// ObserveHandleCount obtains the count and exact process identity on one handle.
func ObserveHandleCount(ctx context.Context, pid uint32, expected time.Time, boot string) (evidence.HandleObservation, bool) {
	if boot == "" {
		return evidence.HandleObservation{}, false
	}
	var count uint32
	var ok bool
	row, _ := observeProcess(ctx, pid, boot, func(h windows.Handle, created time.Time) {
		if created.UnixMilli() != expected.UnixMilli() {
			return
		}
		success, _, _ := getProcessHandleCount.Call(uintptr(h), uintptr(unsafe.Pointer(&count)))
		ok = success != 0
	})
	if !ok || row.Identity == nil || row.Reason.Valid() {
		return evidence.HandleObservation{}, false
	}
	return evidence.HandleObservation{ProcessIdentity: *row.Identity, At: row.Observed, Count: count}, true
}

func observeProcess(ctx context.Context, pid uint32, boot string, collect func(windows.Handle, time.Time)) (evidence.ProcessObservation, time.Time) {
	row := evidence.ProcessObservation{PID: pid, Observed: time.Now().UTC()}
	fail := func(err error) (evidence.ProcessObservation, time.Time) {
		row.Reason, row.Native = identityReason(err), evidence.Code(err, "win32")
		return row, time.Time{}
	}
	if err := ctx.Err(); err != nil {
		return fail(err)
	}
	if pid == 0 {
		return fail(evidence.NotApplicable)
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return fail(err)
	}
	defer windows.CloseHandle(h)
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &creation, &exit, &kernel, &user); err != nil {
		return fail(err)
	}
	if creation == (windows.Filetime{}) {
		return fail(evidence.Malformed)
	}
	started := time.Unix(0, creation.Nanoseconds()).UTC()
	if collect != nil {
		collect(h, started)
	}
	// The zero-timeout wait tests the handle's process object, even if its
	// numeric PID has since been assigned to a different process.
	row.Observed = time.Now().UTC()
	signal, err := windows.WaitForSingleObject(h, 0)
	if err != nil {
		return fail(err)
	}
	if signal != uint32(windows.WAIT_TIMEOUT) {
		return fail(evidence.ObjectAbsent)
	}
	if started.After(row.Observed) {
		return fail(evidence.WindowInsufficient)
	}
	if boot != "" {
		id := evidence.NewProcessIdentity(pid, started, boot)
		row.Identity = &id
	}
	return row, started
}

func IdentitySnapshot(ctx context.Context, limit int) (evidence.ProcessSnapshot, error) {
	started := time.Now()
	result := evidence.ProcessSnapshot{Source: ProcessIdentitySource, BootSource: BootIdentitySource,
		Start: started.UTC(), Rows: []evidence.ProcessObservation{}}
	boot, bootErr := BootIdentifier()
	pids, listErr := platformProcessIDs(ctx)
	var failure error
	if bootErr != nil {
		failure = evidence.Unsupported
	}
	if listErr != nil {
		failure = identityReason(listErr)
	}
	if len(pids) > limit {
		failure = evidence.Budget
	}
	for _, entry := range pids[:min(len(pids), limit)] {
		if ctx.Err() != nil {
			failure = ctx.Err()
			break
		}
		// Toolhelp contributes only candidate PIDs. Creation and liveness are
		// read from the same handle. Toolhelp names and parents are not joined.
		result.Rows = append(result.Rows, ObserveIdentity(ctx, uint32(entry.pid), boot))
	}
	ended := time.Now()
	result.End = ended.UTC()
	if evidence.ClockShifted(started, ended) {
		failure = evidence.WindowInsufficient
		for i := range result.Rows {
			if result.Rows[i].Identity != nil {
				result.Rows[i].Identity, result.Rows[i].Reason = nil, evidence.WindowInsufficient
			}
		}
	}
	result.Reason = evidence.FromError(failure)
	return result, failure
}
