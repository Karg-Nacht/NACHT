// SPDX-License-Identifier: GPL-3.0-only

package evidence

import "time"

// DiagnosticDataset describes the exact scope collected by one Windows source.
type DiagnosticDataset struct {
	Check      string          `json:"check_id"`
	Provider   string          `json:"provider_id"`
	Scope      string          `json:"scope"`
	Observed   time.Time       `json:"observed_at"`
	DurationMS int64           `json:"collection_duration_ms,omitempty"`
	Complete   bool            `json:"complete"`
	Reason     Reason          `json:"reason,omitempty"`
	Native     *NativeCode     `json:"native_code,omitempty"`
	Rows       []DiagnosticRow `json:"rows"`
}

const DiagnosticRowLimit = 1024

// PerformanceContext carries private bracketing observations to the opt-in
// analysis path. The legacy report and its evidence-v1 sidecar omit this data.
type PerformanceContext struct {
	PowerBefore, PowerAfter     DiagnosticDataset
	Commit                      DiagnosticDataset
	DiskBefore, DiskAfter       time.Time
	HandlesBefore, HandlesAfter []HandleObservation
}

type HandleObservation struct {
	ProcessIdentity
	At    time.Time
	Count uint32
}

// Values are formatted scalar facts. Field names carry units and meanings.
type DiagnosticRow struct {
	Entity  string            `json:"entity_id"`
	Values  map[string]string `json:"values,omitempty"`
	Missing map[string]Reason `json:"missing,omitempty"`
	Reason  Reason            `json:"reason,omitempty"`
	Native  *NativeCode       `json:"native_code,omitempty"`
	// DeviceInstance is used only for the keyed local Intelligence identity.
	DeviceInstance  string            `json:"-"`
	StorageIdentity string            `json:"-"`
	Package         *InstalledPackage `json:"-"`
}

// InstalledPackage holds local paths and context used only while matching files.
type InstalledPackage struct {
	Kind, ID, Family, Root, Cache, SID, Name, Publisher, Version string
	Context                                                      uint32
}
