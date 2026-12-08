// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"nacht/internal/evidence"
)

func TestWave05SensorABIAndSATA(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 && (unsafe.Sizeof(kmtAdapterPerformance{}) != 64 ||
		unsafe.Sizeof(kmtAdapterCaps{}) != 40 || unsafe.Sizeof(kmtNodePerformance{}) != 64 || unsafe.Sizeof(kmtQueryInput{}) != 24) {
		t.Fatal("Windows x64 performance query layout changed")
	}
	cold := factRow("fanless")
	kmtPerformanceFacts(cold, kmtAdapterPerformance{}, kmtAdapterCaps{})
	if cold.Missing["wddm_temperature_celsius"] != evidence.Unknown || cold.Missing["wddm_main_fan_rpm"] != evidence.Unknown {
		t.Fatal(cold)
	}
	row := factRow("gpu")
	kmtPerformanceFacts(row, kmtAdapterPerformance{memoryHz: 500000000, temperatureTenthsC: 425}, kmtAdapterCaps{maxFanRPM: 2400})
	if row.Values["wddm_memory_clock_mhz"] != "500" || row.Values["wddm_temperature_celsius"] != "42.5" ||
		row.Values["wddm_main_fan_rpm"] != "0" {
		t.Fatal(row)
	}
	raw := make([]byte, 516)
	raw[100] = 8
	disk := factRow("sata")
	if err := decodeSMARTPrediction(raw, disk); err != nil || disk.Values["smart_predict_failure"] != "false" {
		t.Fatal(disk, err)
	}
	binary.LittleEndian.PutUint32(raw, 1)
	if err := decodeSMARTPrediction(raw, disk); err != nil || disk.Values["smart_predict_failure"] != "true" {
		t.Fatal(disk, err)
	}
	if err := decodeSMARTPrediction(raw[:515], disk); err != evidence.Malformed {
		t.Fatal(err)
	}
}

func TestWave05GraphicsMissingReasonsAndIdentity(t *testing.T) {
	if !validNVIDIAUUID("gpu-71495191-c376-434f-be56-a2ba66fa9828") || validNVIDIAUUID("GeForce RTX 5050") {
		t.Fatal("Accepted GPU identity without a UUID")
	}
	if nvmlStatus(3) != evidence.Unsupported || nvmlStatus(4) != evidence.Restricted || nvmlStatus(12) != evidence.SourceAbsent ||
		nvmlStatus(15) != evidence.ObjectAbsent {
		t.Fatal("Lost NVIDIA failure information")
	}
	luid, ok := wddmMemoryIdentity("luid_0x00000000_0x0000ab12_phys_0")
	if !ok || luid != "00000000:0000ab12" {
		t.Fatal(luid, ok)
	}
	if _, ok := wddmMemoryIdentity("luid_0x00000000_0x0000ab12_phys_1"); ok {
		t.Fatal("Merged a second physical node")
	}
}
