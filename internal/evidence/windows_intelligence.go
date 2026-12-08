// SPDX-License-Identifier: GPL-3.0-only

package evidence

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

const WindowsIntelligenceVersion = 1

type WindowsIntelligence struct {
	Diagnostics   []DiagnosticDataset `json:"diagnostics,omitempty"`
	Version       int                 `json:"version"`
	Events        *EventBatch         `json:"event_log,omitempty"`
	Processes     *ProcessSnapshot    `json:"processes,omitempty"`
	Network       *EndpointBatch      `json:"network,omitempty"`
	Relationships []EventLink         `json:"event_process_relationships,omitempty"`
}

type EventWindow struct {
	Profile string    `json:"profile"`
	Start   time.Time `json:"start_utc"`
	End     time.Time `json:"end_utc"`
	Scope   string    `json:"query_scope"`
}

type EventBatch struct {
	Version               int            `json:"channel_set_version"`
	Window                EventWindow    `json:"window"`
	Source                string         `json:"source"`
	Collected             time.Time      `json:"collected_at"`
	DiscoveryComplete     bool           `json:"discovery_complete"`
	DiscoveryReason       Reason         `json:"discovery_reason,omitempty"`
	DiscoveredTotal       int            `json:"discovered_channel_count"`
	UnsupportedDiscovered int            `json:"unsupported_discovered_count"`
	Channels              []EventChannel `json:"channels"`
	Records               []EventRecord  `json:"records"`
}

type EventChannel struct {
	Channel             string      `json:"channel"`
	Discovered          *bool       `json:"discovered,omitempty"`
	Enabled             *bool       `json:"enabled,omitempty"`
	ConfigurationReason Reason      `json:"configuration_reason,omitempty"`
	Accessible          *bool       `json:"accessible,omitempty"`
	Queried             bool        `json:"queried"`
	Complete            bool        `json:"complete"`
	Count               int         `json:"event_count"`
	Limit               int         `json:"maximum_events"`
	Malformed           int         `json:"malformed_events"`
	Truncated           bool        `json:"truncated"`
	Reason              Reason      `json:"reason,omitempty"`
	Native              *NativeCode `json:"native_code,omitempty"`
}

type EventRecord struct {
	UninterpretedFields int               `json:"uninterpreted_event_data_fields,omitempty"`
	Identity            string            `json:"identity"`
	Channel             string            `json:"channel"`
	Provider            string            `json:"provider"`
	ProviderGUID        string            `json:"provider_guid,omitempty"`
	ID                  uint32            `json:"event_id"`
	Version             *uint8            `json:"event_version,omitempty"`
	Level               *uint8            `json:"level,omitempty"`
	Opcode              *uint8            `json:"opcode,omitempty"`
	Task                *uint16           `json:"task,omitempty"`
	Keywords            string            `json:"keywords,omitempty"`
	RecordID            uint64            `json:"record_id"`
	Created             time.Time         `json:"created_at"`
	Observed            time.Time         `json:"collected_at"`
	Origin              string            `json:"origin_identity"`
	LocalOrigin         bool              `json:"local_origin"`
	ExecutionPID        *uint32           `json:"emitter_pid,omitempty"`
	ExecutionTID        *uint32           `json:"emitter_tid,omitempty"`
	Activity            string            `json:"activity_id,omitempty"`
	RelatedActivity     string            `json:"related_activity_id,omitempty"`
	Parsing             string            `json:"parsing_status"`
	Interpretation      string            `json:"interpretation,omitempty"`
	Data                map[string]uint32 `json:"safe_event_data,omitempty"`
}

func (e EventRecord) Key() string {
	// Stable across overlapping windows. Record number alone is local to a log generation.
	input := fmt.Sprintf("%s\x00%s\x00%d\x00%s\x00%s\x00%d\x00%s\x00%s\x00%s",
		e.Origin, e.Channel, e.RecordID, e.Provider, e.ProviderGUID, e.ID, e.Created.Format(time.RFC3339Nano), e.Activity, e.RelatedActivity)
	return fmt.Sprintf("evt-%x", sha256.Sum256([]byte(input)))
}

func EventOrigin(computer string) string {
	return fmt.Sprintf("host-%x", sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(computer)))))
}

type ProcessIdentity struct {
	ID      string    `json:"id"`
	PID     uint32    `json:"pid"`
	Created time.Time `json:"created_at"`
	Boot    string    `json:"boot_id"`
}

func NewProcessIdentity(pid uint32, creation time.Time, boot string) ProcessIdentity {
	if pid == 0 || creation.IsZero() || boot == "" {
		return ProcessIdentity{}
	}
	creation = creation.UTC()
	input := fmt.Sprintf("%s/%d/%s", boot, pid, creation.Format(time.RFC3339Nano))
	return ProcessIdentity{ID: fmt.Sprintf("proc-%x", sha256.Sum256([]byte(input))), PID: pid, Created: creation, Boot: boot}
}

type ProcessObservation struct {
	PID      uint32           `json:"pid"`
	Identity *ProcessIdentity `json:"identity,omitempty"`
	Observed time.Time        `json:"observed_at"`
	Reason   Reason           `json:"reason,omitempty"`
	Native   *NativeCode      `json:"native_code,omitempty"`
}

type ProcessSnapshot struct {
	Source     string               `json:"source"`
	BootSource string               `json:"boot_source"`
	Start      time.Time            `json:"started_at"`
	End        time.Time            `json:"completed_at"`
	Reason     Reason               `json:"reason,omitempty"`
	Rows       []ProcessObservation `json:"rows"`
}

type EndpointObservation struct {
	BoundAt  *time.Time       `json:"endpoint_bound_at,omitempty"`
	Row      int              `json:"legacy_row_index"`
	Protocol string           `json:"protocol"`
	Family   uint32           `json:"address_family"`
	State    string           `json:"tcp_state,omitempty"`
	PID      uint32           `json:"owner_pid"`
	Start    time.Time        `json:"table_started_at"`
	End      time.Time        `json:"table_completed_at"`
	Status   string           `json:"attribution_status"`
	Reason   Reason           `json:"reason,omitempty"`
	Process  *ProcessIdentity `json:"process,omitempty"`
	Before   *time.Time       `json:"process_observed_before,omitempty"`
	After    *time.Time       `json:"process_observed_after,omitempty"`
}

type EndpointBatch struct {
	Source string                `json:"source"`
	Rows   []EndpointObservation `json:"rows"`
}

const (
	Linked     = "verified"
	Unresolved = "unresolved"
	Ambiguous  = "ambiguous"
)

func BindEndpoint(endpoint EndpointObservation, before, after ProcessObservation) EndpointObservation {
	endpoint.Status = Unresolved
	switch {
	case endpoint.PID == 0:
		endpoint.Reason = NotApplicable
	case endpoint.Reason.Valid() && endpoint.BoundAt == nil:
	case before.Reason == Restricted || after.Reason == Restricted:
		endpoint.Reason = Restricted
	case before.Identity == nil || after.Identity == nil:
		endpoint.Reason = ObjectAbsent
		if before.Reason.Valid() {
			endpoint.Reason = before.Reason
		}
		if after.Reason.Valid() {
			endpoint.Reason = after.Reason
		}
	case before.Identity.PID != endpoint.PID || after.Identity.PID != endpoint.PID ||
		before.Identity.ID == "" || *before.Identity != *after.Identity:
		endpoint.Status, endpoint.Reason = Ambiguous, Partial
	case endpoint.BoundAt == nil:
		endpoint.Reason = WindowInsufficient
	case endpoint.BoundAt.Before(before.Identity.Created):
		endpoint.Status, endpoint.Reason = Ambiguous, Stale
	case endpoint.BoundAt.After(endpoint.End) || before.Observed.IsZero() || after.Observed.IsZero() ||
		endpoint.Start.IsZero() || endpoint.End.Before(endpoint.Start) ||
		before.Observed.After(endpoint.Start) || after.Observed.Before(endpoint.End) ||
		before.Identity.Created.After(before.Observed):
		endpoint.Reason = WindowInsufficient
	default:
		endpoint.Status, endpoint.Process = Linked, before.Identity
		endpoint.Before, endpoint.After = &before.Observed, &after.Observed
	}
	return endpoint
}

type EventLink struct {
	Type       string   `json:"relationship_type"`
	Event      string   `json:"event_identity"`
	Process    string   `json:"process_identity,omitempty"`
	Candidates []string `json:"candidate_process_identities,omitempty"`
	Status     string   `json:"identity_match_status"`
	Confidence string   `json:"confidence"`
	Reason     Reason   `json:"reason,omitempty"`
	Evidence   []string `json:"supporting_evidence,omitempty"`
	DeltaMS    *int64   `json:"event_minus_creation_ms,omitempty"`
}

func LinkEvents(events []EventRecord, snapshots ...*ProcessSnapshot) []EventLink {
	index := map[uint32][]ProcessObservation{}
	for _, snapshot := range snapshots {
		if snapshot != nil {
			for _, row := range snapshot.Rows {
				index[row.PID] = append(index[row.PID], row)
			}
		}
	}
	var links []EventLink
	for _, event := range events {
		if event.Interpretation != "process_created" {
			continue
		}
		link := EventLink{Type: "process_creation", Event: event.Identity, Status: Unresolved, Confidence: "none", Reason: WindowInsufficient}
		pid := event.Data["NewProcessId"]
		if pid == 0 || !event.LocalOrigin {
			link.Reason = Unknown
			links = append(links, link)
			continue
		}
		seen := map[string]bool{}
		for _, row := range index[pid] {
			if row.Identity == nil {
				if row.Reason == Restricted {
					link.Reason = Restricted
				}
				continue
			}
			if row.PID != row.Identity.PID || seen[row.Identity.ID] {
				continue
			}
			delta := event.Created.Sub(row.Identity.Created)
			if delta < 0 || delta > time.Second || row.Observed.Before(event.Created) {
				continue
			}
			seen[row.Identity.ID] = true
			link.Candidates = append(link.Candidates, row.Identity.ID)
			ms := delta.Milliseconds()
			link.DeltaMS = &ms
		}
		switch len(link.Candidates) {
		case 0:
		case 1:
			link.Status, link.Confidence, link.Reason = "supported", "moderate", ""
			link.Process, link.Candidates = link.Candidates[0], nil
			link.Evidence = []string{"Security 4688 NewProcessId", "GetProcessTimes creation time", "same-local-origin event inside the verified process lifetime and within one second of creation"}
		default:
			link.Status, link.Reason, link.DeltaMS = Ambiguous, Partial, nil
		}
		links = append(links, link)
	}
	return links
}

// ClockShifted compares wall time with the monotonic duration from time.Now.
func ClockShifted(start, end time.Time) bool {
	wall := end.UTC().Sub(start.UTC())
	drift := wall - end.Sub(start)
	return wall < 0 || drift > 50*time.Millisecond || drift < -50*time.Millisecond
}
