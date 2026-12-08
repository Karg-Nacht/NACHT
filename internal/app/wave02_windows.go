// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/processes"
	"nacht/internal/scan"
)

const attributedEndpointSource = "ip-helper-attributed"

var processCoverageField = evidence.Field{ID: "verified_process_instances", Scope: "visible-processes"}

type eventProgressKey struct{}

func waveCapability(id string) bool {
	return strings.HasPrefix(id, "eventlog.records.") || id == "process.identity" || id == "network.endpoint_attribution" || strings.HasPrefix(id, "diagnostic.")
}

func waveProvider(id string) bool {
	return strings.HasPrefix(id, eventLogSource+"-") || id == processes.ProcessIdentitySource || id == attributedEndpointSource || strings.HasPrefix(id, "PV")
}
func eventProfileByName(name string) (eventProfile, bool) {
	for _, profile := range eventProfiles {
		if profile.name == name {
			return profile, true
		}
	}
	return eventProfile{}, false
}

func (a *App) registerWaveProviders() error {
	a.waveProvidersOnce.Do(func() {
		r := a.Registry()
		register := func(id, capability, name, category string, budget time.Duration, collect func(context.Context) (core.Observation, error)) error {
			meta := core.Capability{ID: capability, Name: name, Category: category, Description: name,
				Platforms: []string{"windows"}, Permissions: []string{"current Windows token"}, Unit: "count"}
			if err := r.RegisterCapability(meta); err != nil {
				return err
			}
			return r.Register(core.Provider{Metadata: core.Metadata{ID: id, Name: name, Platforms: meta.Platforms,
				Capabilities: []string{capability}, Priority: 100, Timeout: budget, Interval: 2 * time.Second}, Collect: collect})
		}
		for _, profile := range eventProfiles {
			id, capability := eventLogSource+"-"+profile.name, "eventlog.records."+profile.name
			err := register(id, capability, "Local Windows Event Log ("+profile.name+")", "diagnostics", 5*time.Second,
				func(ctx context.Context) (core.Observation, error) {
					batch, err := collectEventLog(ctx, profile, func(part evidence.EventBatch) {
						core.PublishObservation(ctx, waveObservation(capability, part, len(part.Records), evidence.Partial, true))
						if publish, ok := ctx.Value(eventProgressKey{}).(func(evidence.EventBatch)); ok {
							publish(part)
						}
					})
					read := slices.ContainsFunc(batch.Channels, func(s evidence.EventChannel) bool { return s.Queried })
					// Security is optional. Its ACL remains visible in channel coverage.
					requiredRead := slices.ContainsFunc(batch.Channels, func(s evidence.EventChannel) bool {
						return s.Channel != "Security" && s.Queried
					})
					if requiredRead && err == evidence.Restricted && batch.Channels[0].Reason == "" && batch.Channels[1].Reason == "" {
						return waveObservation(capability, batch, len(batch.Records), evidence.Partial, true), nil
					}
					return waveObservation(capability, batch, len(batch.Records), err, read), err
				})
			if err != nil {
				a.waveProvidersErr = err
				return
			}
		}
		if err := register(processes.ProcessIdentitySource, "process.identity", "Verified Windows process instances", "process", 4*time.Second,
			func(ctx context.Context) (core.Observation, error) {
				snapshot, err := processes.IdentitySnapshot(ctx, inventoryLimit)
				o := processCoverage(snapshot)
				var count int
				if o.Value != nil {
					count = int(*o.Value)
				}
				var issue error
				if o.State != evidence.Observed {
					issue = o.Reason
				}
				return waveObservation("process.identity", snapshot, count, issue, o.Value != nil), err
			}); err != nil {
			a.waveProvidersErr = err
			return
		}
		a.waveProvidersErr = register(attributedEndpointSource, "network.endpoint_attribution", "Temporally verified endpoint owners", "network", 5*time.Second,
			func(ctx context.Context) (core.Observation, error) {
				data := collectAttributedEndpointsWithCheckpoint(ctx, func(part endpointInventory) {
					core.PublishObservation(ctx, waveObservation("network.endpoint_attribution", part, 0, evidence.Partial, len(part.fields) != 0))
				})
				count := 0
				for _, endpoint := range data.windows.Rows {
					if endpoint.Status == evidence.Linked {
						count++
					}
				}
				read := slices.ContainsFunc(data.fields, func(o evidence.Observation) bool { return o.Value != nil })
				issue := data.err
				if issue == nil && count != len(data.windows.Rows) {
					issue = evidence.Partial
				}
				return waveObservation("network.endpoint_attribution", data, count, issue, read), data.err
			})
		if a.waveProvidersErr == nil {
			a.waveProvidersErr = a.registerDiagnosticSources()
		}
	})
	return a.waveProvidersErr
}

func waveObservation(capability string, data any, count int, issue error, usable bool) core.Observation {
	sample := core.Sample{Capability: capability, Status: core.Available, Value: count}
	if issue != nil {
		sample.Status, sample.Missing = core.Partial, windowsMissing(issue)
	}
	if !usable {
		sample.Status, sample.Value = core.Unavailable, nil
	}
	return core.Observation{Data: data, Samples: []core.Sample{sample}}
}

func waveAttempts(r *core.Registry, providers ...string) []evidence.Attempt {
	_, attempts := r.EvidenceForDiscovery()
	return slices.DeleteFunc(attempts, func(a evidence.Attempt) bool { return !slices.Contains(providers, a.Provider) })
}

func (a *App) waveProcesses(ctx context.Context) *evidence.ProcessSnapshot {
	r := a.Registry()
	if !r.AllowsProvider("process.identity", processes.ProcessIdentitySource) {
		return nil
	}
	r.Poll(ctx, []string{processes.ProcessIdentitySource}, false, false, true)
	data, _ := r.DataSince(processes.ProcessIdentitySource, time.Now().Add(-6*time.Second))
	if snapshot, ok := data.(evidence.ProcessSnapshot); ok {
		return &snapshot
	}
	return nil
}

func eventCoverageFields() []evidence.Field {
	fields := []evidence.Field{{ID: "event_channel_discovery", Scope: eventLogScope}}
	for _, channel := range eventChannels {
		fields = append(fields, evidence.Field{ID: "event_records", Scope: channel})
	}
	return fields
}

func eventCoverage(batch evidence.EventBatch) []evidence.Observation {
	discovery := evidence.Observation{Field: eventCoverageFields()[0], Provider: batch.Source}
	discovery.SetTime(batch.Collected)
	discovered := int64(batch.DiscoveredTotal)
	if batch.DiscoveryComplete {
		discovery.State, discovery.Value = evidence.Observed, &discovered
	} else if discovered != 0 {
		discovery.State, discovery.Value, discovery.Reason = evidence.Incomplete, &discovered, batch.DiscoveryReason
	} else {
		discovery.State, discovery.Reason = evidence.Missing, batch.DiscoveryReason
	}
	out := []evidence.Observation{discovery}
	for _, channel := range batch.Channels {
		o := evidence.Observation{Field: evidence.Field{ID: "event_records", Scope: channel.Channel}, Provider: batch.Source,
			Native: channel.Native, Reason: channel.Reason}
		o.SetTime(batch.Collected)
		count := int64(channel.Count)
		switch {
		case channel.Complete:
			o.State, o.Value, o.Reason = evidence.Observed, &count, ""
		case channel.Queried:
			o.State, o.Value = evidence.Incomplete, &count
			if !o.Reason.Valid() {
				o.Reason = evidence.Partial
			}
		default:
			o.State = evidence.Missing
			if !o.Reason.Valid() {
				o.Reason = evidence.Unknown
			}
		}
		out = append(out, o)
	}
	return out
}

func eventHeaderFor(event evidence.EventRecord) eventHeader {
	var value eventHeader
	value.System.Provider.Name, value.System.EventID = event.Provider, event.ID
	if event.Level != nil {
		value.System.Level = int(*event.Level)
	}
	value.System.Channel = event.Channel
	value.System.TimeCreated.Time = event.Created.Format(time.RFC3339Nano)
	return value
}

func waveEventResult(batch evidence.EventBatch, err error) scan.Result {
	// Keep the familiar error-only result projection. The opt-in envelope
	// carries the selected window and the full normalized collection.
	var entries []eventHeader
	limits := map[string]int{}
	for _, event := range batch.Records {
		if event.Channel == "Security" || event.Level == nil || (*event.Level != 1 && *event.Level != 2) ||
			limits[event.Channel] >= 30 {
			continue
		}
		limits[event.Channel]++
		entries = append(entries, eventHeaderFor(event))
	}
	queried := slices.ContainsFunc(batch.Channels, func(s evidence.EventChannel) bool { return s.Queried && s.Channel != "Security" })
	if queried && err != nil {
		err = nil // keep the result usable, with partial field coverage below
	}
	result := inventory(entries, fmt.Sprintf("%d events in the %s window", len(batch.Records), batch.Window.Profile), err)
	if len(entries) != 0 && result.Status == scan.Info {
		result.Status = scan.Warning
	}
	if queried && slices.ContainsFunc(batch.Channels, func(s evidence.EventChannel) bool { return s.Channel != "Security" && !s.Complete }) {
		result.Missing = evidence.Partial
	}
	result.Intelligence = &evidence.WindowsIntelligence{Events: &batch}
	result.Observations = eventCoverage(batch)
	return result
}

// The default projection keeps the existing two-channel, error-only query.
// The old transport is equivalent only for this exact filter and window.
func (a *App) scanEventSummary(ctx context.Context) scan.Result {
	end := time.Now().UTC()
	window := evidence.EventWindow{Start: end.Add(-7 * 24 * time.Hour), End: end, Scope: legacyEventScope}
	for _, proc := range []*windows.LazyProc{evtQuery, evtNext, evtRender, evtClose, evtCancel} {
		if err := proc.Find(); err != nil {
			return scanEventsUtility(ctx, window)
		}
	}
	var mu sync.Mutex
	var partial []eventHeader
	var failure error
	result, err := core.RunNative(ctx, a.Registry(), core.NativeEventSummary, 5*time.Second, func(work context.Context) (scan.Result, error) {
		return collectEventSummary(ctx, work, window, func(entries []eventHeader, issue error) {
			mu.Lock()
			partial, failure = entries, issue
			mu.Unlock()
		}), nil
	})
	if err != nil {
		mu.Lock()
		defer mu.Unlock()
		return eventSummaryResult(partial, errors.Join(failure, err))
	}
	return result
}

func collectEventSummary(parent, ctx context.Context, window evidence.EventWindow, retain func([]eventHeader, error)) scan.Result {
	var entries []eventHeader
	var failure error
	publish := func() {
		partial := slices.Clone(entries)
		retain(partial, failure)
		if len(partial) != 0 {
			checkpoint := eventSummaryResult(partial, failure)
			checkpoint.Summary = fmt.Sprintf("%d recent error or critical events preserved", len(partial))
			scan.Publish(parent, checkpoint)
		}
	}
	for _, channel := range eventChannels[:2] {
		state := evidence.EventChannel{Channel: channel, Limit: 30}
		channelCtx, cancel := context.WithTimeout(ctx, 1100*time.Millisecond)
		queryEvents(channelCtx, windows.StringToUTF16Ptr(channel), window, &state, "", func(event evidence.EventRecord) {
			entries = append(entries, eventHeaderFor(event))
		}, publish)
		cancel()
		if state.Reason.Valid() && !state.Truncated {
			failure = errors.Join(failure, state.Reason)
		}
		publish()
	}
	return eventSummaryResult(entries, failure)
}

func eventSummaryResult(entries []eventHeader, failure error) scan.Result {
	result := inventory(entries, fmt.Sprintf("%d recent error or critical events", len(entries)), failure)
	if result.Status == scan.Info && len(entries) != 0 {
		result.Status = scan.Warning
	}
	return result
}
func (a *App) scanEvents(ctx context.Context, input scan.Input) scan.Result {
	if !input.Extended {
		return a.scanEventSummary(ctx)
	}
	profile, _ := eventProfileByName(input.EventWindow)
	r := a.Registry()
	provider := eventLogSource + "-" + profile.name
	if !r.AllowsProvider("eventlog.records."+profile.name, provider) {
		return inventory(nil, "Preferred Event Log provider unavailable", evidence.SourceAbsent)
	}
	work := context.WithValue(ctx, eventProgressKey{}, func(batch evidence.EventBatch) {
		scan.Publish(ctx, waveEventResult(batch, nil))
	})
	started := time.Now()
	r.Poll(work, []string{provider}, false, true, true)
	data, err := r.DataSince(provider, started)
	batch, ok := data.(evidence.EventBatch)
	if !ok {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		result := inventory(nil, "Native Windows Event Log collection unavailable", err)
		result.Attempts = waveAttempts(r, provider)
		return result
	}
	result := waveEventResult(batch, err)
	if slices.ContainsFunc(batch.Records, func(event evidence.EventRecord) bool {
		return event.Interpretation == "process_created"
	}) {
		scan.Publish(ctx, result)
		result.Intelligence = &evidence.WindowsIntelligence{Events: &batch, Processes: a.waveProcesses(ctx)}
	}
	result.Attempts = waveAttempts(r, provider, processes.ProcessIdentitySource)
	return result
}

func processCoverage(snapshot evidence.ProcessSnapshot) evidence.Observation {
	o := evidence.Observation{Field: processCoverageField, Provider: snapshot.Source}
	o.SetTime(snapshot.End)
	var verified int64
	for _, row := range snapshot.Rows {
		if row.Identity != nil {
			verified++
		}
	}
	switch {
	case snapshot.Reason.Valid() && verified == 0:
		o.State, o.Reason = evidence.Missing, snapshot.Reason
	case snapshot.Reason.Valid() || int(verified) != len(snapshot.Rows):
		o.State, o.Reason, o.Value = evidence.Incomplete, evidence.Partial, &verified
	default:
		o.State, o.Value = evidence.Observed, &verified
	}
	return o
}

func collectAttributedEndpointsWithCheckpoint(ctx context.Context, checkpoint func(endpointInventory)) endpointInventory {
	started := time.Now()
	before, _ := processes.IdentitySnapshot(ctx, inventoryLimit)
	prior := make(map[uint32]evidence.ProcessObservation, len(before.Rows))
	boot := ""
	for _, row := range before.Rows {
		prior[row.PID] = row
		if row.Identity != nil {
			boot = row.Identity.Boot
		}
	}
	batch := &evidence.EndpointBatch{Source: attributedEndpointSource, Rows: []evidence.EndpointObservation{}}
	data := collectEndpointTables(ctx, true, func(i int, row endpointRecord, start, end time.Time, gap evidence.Reason) {
		batch.Rows = append(batch.Rows, evidence.EndpointObservation{Row: i, Protocol: row.Protocol, Family: row.Family,
			State: row.Status, PID: uint32(row.Pid), Start: start, End: end, BoundAt: row.BoundAt, Reason: gap})
	})
	data.windows = batch
	if checkpoint != nil && len(batch.Rows) != 0 {
		copyBatch := *batch
		copyBatch.Rows = slices.Clone(batch.Rows)
		for i, row := range copyBatch.Rows {
			copyBatch.Rows[i] = evidence.BindEndpoint(row,
				evidence.ProcessObservation{Reason: evidence.Partial}, evidence.ProcessObservation{})
		}
		part := data
		part.windows = &copyBatch
		checkpoint(part)
	}
	after := map[uint32]evidence.ProcessObservation{}
	for i, row := range batch.Rows {
		first, found := prior[row.PID]
		if !found && before.Reason.Valid() {
			first.Reason = before.Reason
		}
		last, observed := after[row.PID]
		if !observed {
			last = processes.ObserveIdentity(ctx, row.PID, boot)
			after[row.PID] = last
		}
		batch.Rows[i] = evidence.BindEndpoint(row, first, last)
	}
	if evidence.ClockShifted(started, time.Now()) {
		for i, row := range batch.Rows {
			if row.Status == evidence.Linked || row.End.Before(row.Start) {
				row.Status, row.Reason = evidence.Unresolved, evidence.WindowInsufficient
				row.Process, row.Before, row.After = nil, nil, nil
				batch.Rows[i] = row
			}
		}
	}
	return data
}

func (a *App) waveEndpoints(ctx context.Context) endpointInventory {
	r := a.Registry()
	earliest := time.Now().Add(-3 * time.Second)
	r.Poll(ctx, []string{attributedEndpointSource}, false, false, true)
	value, err := r.DataSince(attributedEndpointSource, earliest)
	if snapshot, ok := value.(endpointInventory); ok {
		if snapshot.err == nil {
			snapshot.err = err
		}
		return snapshot
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return endpointInventory{err: err}
}

func endpointAttributionCoverage(batch evidence.EndpointBatch, fields []evidence.Observation) []evidence.Observation {
	counts, linked := map[string]int64{}, map[string]int64{}
	for _, row := range batch.Rows {
		scope := row.Protocol + "4"
		if row.Family == windows.AF_INET6 {
			scope = row.Protocol + "6"
		}
		if row.Reason != evidence.NotApplicable {
			counts[scope]++
		}
		if row.Status == evidence.Linked {
			linked[scope]++
		}
	}
	out := make([]evidence.Observation, len(fields))
	for i, o := range fields {
		scope := o.Scope
		o.Field.ID, o.Provider = "endpoint_attribution", batch.Source
		if o.State != evidence.Missing {
			count := linked[scope]
			o.Value = &count
			if count != counts[scope] && o.State == evidence.Observed {
				o.State, o.Reason = evidence.Incomplete, evidence.Partial
			}
		}
		out[i] = o
	}
	return out
}
