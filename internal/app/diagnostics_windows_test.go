// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
	"nacht/internal/scan"
)

func TestDiagnosticSourcesPreserveReasonsAndCheckpoints(t *testing.T) {
	for _, source := range diagnosticSources {
		t.Run(source.id, func(t *testing.T) {
			for _, reason := range []evidence.Reason{evidence.Restricted, evidence.SourceAbsent, evidence.ObjectAbsent,
				evidence.Unsupported, evidence.Disabled, evidence.Stale, evidence.Timeout, evidence.Budget, evidence.Malformed, evidence.Transient} {
				d := source.observation(nil, reason).Data.(evidence.DiagnosticDataset)
				if d.Complete || d.Reason != reason || d.Provider != source.id || len(d.Rows) != 0 {
					t.Fatalf("%s: %+v", reason, d)
				}
			}
			row := factRow("fixture")
			fact(row, "value", 0)
			row.Missing["unavailable"] = evidence.Restricted
			d := source.observation([]evidence.DiagnosticRow{row}, nil).Data.(evidence.DiagnosticDataset)
			fact(row, "value", 100)
			if d.Complete || d.Reason != evidence.Partial || d.Rows[0].Values["value"] != "0" || d.Rows[0].Missing["unavailable"] != evidence.Restricted {
				t.Fatalf("checkpoint lost or changed: %+v", d)
			}
			empty := source.observation([]evidence.DiagnosticRow{}, nil).Data.(evidence.DiagnosticDataset)
			if !empty.Complete || empty.Rows == nil {
				t.Fatalf("confirmed empty collection: %+v", empty)
			}
		})
	}
}

func TestDiagnosticInventoryPreservesRowsAtPayloadLimit(t *testing.T) {
	rows := make([]evidence.DiagnosticRow, evidence.DiagnosticRowLimit+1)
	for i := range rows {
		rows[i] = factRow(fmt.Sprintf("test-object-%d", i))
	}
	dataset := diagnosticSources[0].observation(rows, nil).Data.(evidence.DiagnosticDataset)
	if len(dataset.Rows) != evidence.DiagnosticRowLimit || dataset.Reason != evidence.Budget ||
		dataset.Rows[0].Entity != "test-object-0" || dataset.Complete {
		t.Fatalf("Unexpected cutoff: %d rows, %s", len(dataset.Rows), dataset.Reason)
	}
}

func TestTopologyMultipleGroupsAndMalformedLayout(t *testing.T) {
	var raw []byte
	le := binary.LittleEndian
	add := func(kind uint32, content []byte) {
		var h [8]byte
		le.PutUint32(h[:], kind)
		le.PutUint32(h[4:], uint32(len(content)+8))
		raw = append(raw, h[:]...)
		raw = append(raw, content...)
	}
	groups := make([]byte, 24+2*48)
	le.PutUint16(groups[2:], 2)
	groups[24], groups[25], groups[72], groups[73] = 64, 64, 64, 6
	add(4, groups)
	for i := 0; i < 35; i++ {
		core := make([]byte, 40)
		le.PutUint16(core[22:], 1)
		le.PutUint64(core[24:], 3<<(2*(i%32)))
		le.PutUint16(core[32:], uint16(i/32))
		add(0, core)
	}
	nodes := make([]byte, 56)
	le.PutUint16(nodes[22:], 2)
	le.PutUint64(nodes[24:], 1)
	le.PutUint64(nodes[40:], 1)
	le.PutUint16(nodes[48:], 1)
	add(6, nodes)
	parsed, err := topologyRows(raw)
	if err != nil || parsed[0].Values["logical_processors"] != "70" || parsed[0].Values["physical_cores"] != "35" || parsed[2].Entity != "group-1" {
		t.Fatalf("topology count: %+v %v", parsed, err)
	}
	if _, err := topologyRows(raw[:len(raw)-1]); err != evidence.Malformed {
		t.Fatalf("bad NUMA record: %v", err)
	}
}

func TestCommitUnitsAndSMBIOSBounds(t *testing.T) {
	row, err := commitRow(nativePerformanceInfo{PageSize: 4096, CommitTotal: 990, CommitLimit: 1000, CommitPeak: 995, PhysicalAvailable: 2})
	if err != nil || row.Values["commit_headroom_bytes"] != "40960" || row.Values["physical_available_bytes"] != "8192" {
		t.Fatalf("commit: %+v %v", row, err)
	}
	content := make([]byte, 34)
	content[0], content[1], content[16], content[18], content[23], content[24] = 17, 34, 1, 26, 2, 3
	binary.LittleEndian.PutUint16(content[12:], 8192)
	binary.LittleEndian.PutUint16(content[32:], 3200)
	payload := append(content, []byte("DIMM A1\x00Vendor\x00private-serial\x00\x00\x7f\x04\x00\x00\x00\x00")...)
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header[4:], uint32(len(payload)))
	raw := append(header, payload...)
	rows, err := smbiosRows(raw)
	if err != nil || len(rows) != 1 || rows[0].Values["capacity_bytes"] != "8589934592" || rows[0].Values["configured_megatransfers_per_second"] != "3200" ||
		strings.Contains(fmt.Sprint(rows), "private-serial") {
		t.Fatalf("DIMM: %+v %v", rows, err)
	}
	if _, err := smbiosRows(raw[:len(raw)-1]); err != evidence.Malformed {
		t.Fatalf("malformed fixture: %v", err)
	}
}

func TestGraphicsInstanceAndPowerSentinels(t *testing.T) {
	a, _, _, ok := engineIdentity("pid_42_luid_0x00000000_0x00000012_phys_0_eng_0_engtype_3D")
	b, _, _, other := engineIdentity("pid_42_luid_0x00000001_0x00000012_phys_0_eng_0_engtype_3D")
	if !ok || !other || a == b || a != "00000000:00000012" {
		t.Fatal(a, b)
	}
	if _, _, _, ok := engineIdentity("invalid"); ok {
		t.Fatal("accepted malformed engine identity")
	}
	noBattery := powerStatusRow(nativePowerStatus{AC: 1, BatteryFlag: 128, Percent: 255})
	unknown := powerStatusRow(nativePowerStatus{AC: 255, BatteryFlag: 255, Percent: 255, SecondsRemaining: 0xffffffff})
	charging := powerStatusRow(nativePowerStatus{AC: 1, BatteryFlag: 8, Percent: 55})
	if noBattery.Values["battery_present"] != "false" || noBattery.Missing["battery_percent"] != evidence.NotApplicable ||
		unknown.Missing["battery_present"] != evidence.Unknown || unknown.Missing["battery_percent"] != evidence.Unknown ||
		charging.Values["battery_percent"] != "55" || charging.Values["charging"] != "true" {
		t.Fatal(noBattery, unknown, charging)
	}
}

func TestStorageMultipleExtentsAndNVMeCounterWidths(t *testing.T) {
	raw := make([]byte, 56)
	binary.LittleEndian.PutUint32(raw, 2)
	binary.LittleEndian.PutUint32(raw[8:], 4)
	binary.LittleEndian.PutUint64(raw[24:], 4096)
	binary.LittleEndian.PutUint32(raw[32:], 8)
	binary.LittleEndian.PutUint64(raw[48:], 8192)
	extents, err := volumeExtents(raw)
	if err != nil || len(extents) != 2 || extents[1].disk != 8 || extents[1].length != 8192 {
		t.Fatal(extents, err)
	}
	if _, err := volumeExtents(raw[:32]); err != evidence.Malformed {
		t.Fatalf("accepted partial extent: %v", err)
	}
	data := make([]byte, 512)
	copy(data[160:], bytes.Repeat([]byte{0xff}, 16))
	row := factRow("nvme")
	if err := decodeNVMeHealth(data, row); err != nil || row.Values["media_errors"] != "340282366920938463463374607431768211455" || row.Missing["temperature_kelvin"] != evidence.Unknown {
		t.Fatalf("NVMe fields: %+v %v", row, err)
	}
	if err := decodeNVMeHealth(data[:31], row); err != evidence.Malformed {
		t.Fatalf("accepted undersized health page: %v", err)
	}
	if storageReason(windows.ERROR_ACCESS_DENIED) != evidence.Restricted || storageReason(windows.ERROR_INVALID_FUNCTION) != evidence.Unsupported {
		t.Fatal("storage reasons")
	}
	ref := `\\.\root\Microsoft\Windows\Storage:MSFT_PhysicalDisk.ObjectId="a\\b"`
	if actual := storageObjectKey(ref); actual != `a\b` {
		t.Fatalf("Storage Spaces identity %q", actual)
	}
}

func TestTaskRegistrationAndFailureEpisodeSeparation(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	record := evidence.EventRecord{Channel: "Security", Provider: "Microsoft-Windows-Security-Auditing", ID: 4698, Created: at}
	task := interpretScopedEvent(`<Event xmlns="http://schemas.microsoft.com/win/2004/08/events/event"><EventData><Data Name="TaskName">\Scheduler\Test</Data></EventData></Event>`, record)
	if task.category != "task_registered" || task.entity != privateIdentity("task", `\Scheduler\Test`) {
		t.Fatalf("wrong task event: %+v", task)
	}
	base := scopedEvent{event: evidence.EventRecord{Channel: "System", Provider: "Microsoft-Windows-WHEA-Logger", ID: 17, Identity: "a", Created: at},
		category: "hardware_error_report", entity: "case-a"}
	next, other := base, base
	next.event.Identity, next.event.Created = "b", at.Add(2*time.Minute)
	other.event.Identity, other.event.Created, other.entity = "c", at.Add(3*time.Minute), "case-b"
	rows := failureEpisodes([]scopedEvent{base, base, next, other})
	if len(rows) != 1 || rows[0].Values["distinct_episode_count"] != "2" || rows[0].Missing["root_cause"] != evidence.Unknown {
		t.Fatalf("episodes: %+v", rows)
	}
	row := factRow("volume")
	fact(row, "conversion_status", "1")
	fact(row, "protection_status", "0")
	fact(row, "lock_status", "1")
	interpretVolumeProtection(row)
	if row.Values["lock"] != "locked" || row.Values["fully_encrypted_with_protection_off"] != "true" {
		t.Fatal(row)
	}
}

func TestMSIRegistryJoinUsesProductIdentityAndScope(t *testing.T) {
	const code = "{A268BC5B-D86C-407B-AC44-50F2735720A1}"
	machine := factRow("machine")
	fact(machine, "product_code", code)
	fact(machine, "context", "machine")
	unmanaged := factRow("user")
	fact(unmanaged, "product_code", code)
	fact(unmanaged, "context", "current_user_unmanaged")
	result := scan.Result{Data: []applicationInfo{{productCode: code, Scope: "machine (64-bit)"}},
		Intelligence: &evidence.WindowsIntelligence{Diagnostics: []evidence.DiagnosticDataset{{Provider: "PV21-msi", Rows: []evidence.DiagnosticRow{machine, unmanaged}}}}}
	attachMSIRegistry(&result)
	rows := result.Intelligence.Diagnostics[0].Rows
	if rows[0].Values["uninstall_registry_view"] != "machine (64-bit)" || rows[1].Values["uninstall_registry_view"] != "" || machine.Values["uninstall_registry_view"] != "" {
		t.Fatalf("incorrect source attachment: %+v", rows)
	}
}

func TestWave041NativePCIMetadata(t *testing.T) {
	const instance = `PCI\VEN_10DE&DEV_2204&SUBSYS_12345678\4&01234567&0&00`
	values := map[string]string{"ValidBits": "0xdf", "Segment": "0x1", "Bus": "0x2", "Device": "0x1", "Function": "0", "VendorID": "0x10de", "DeviceID": "0x2204"}
	want := pnpPCIComponent(instance, "PCI segment 1 bus 2, device 1, function 0", 2, 1<<16)
	if want != "0001:02:01.0/10de:2204" || wheaPCIComponent(values) != want {
		t.Fatalf("different PCI identities: %q, %q", want, wheaPCIComponent(values))
	}
	if pnpPCIComponent(instance, "PCI-шина 2, устройство 1, функция 0", 2, 1<<16) != "0000:02:01.0/10de:2204" ||
		pnpPCIComponent(instance, "Similar GPU", 2, 1<<16) != "" ||
		pnpPCIComponent(instance, "PCI bus 2, device 32, function 0", 2, 32<<16) != "" ||
		pnpPCIComponent(instance, "PCI bus 9, device 1, function 0", 2, 1<<16) != "" {
		t.Fatal("invalid SetupAPI location was used")
	}
	values["ValidBits"] = "0x7"
	if wheaPCIComponent(values) != "" {
		t.Fatal("WHEA reported that the DeviceId was invalid")
	}
}
