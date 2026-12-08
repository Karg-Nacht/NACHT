// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

const eventLogSource = "windows-event-log"
const eventLogScope = "local-channels-v1"
const legacyEventScope = "legacy-error-summary"
const maxEventXML = 128 << 10

var eventChannels = [...]string{"System", "Application", "Security"}

type eventProfile struct {
	name   string
	window time.Duration
	limit  int
}

var eventProfiles = [...]eventProfile{
	{"quick", 15 * time.Minute, 48},
	{"standard", 24 * time.Hour, 128},
	{"extended", 7 * 24 * time.Hour, 192},
}

var wevtapi = windows.NewLazySystemDLL("wevtapi.dll")
var evtQuery = wevtapi.NewProc("EvtQuery")
var evtNext = wevtapi.NewProc("EvtNext")
var evtRender = wevtapi.NewProc("EvtRender")
var evtClose = wevtapi.NewProc("EvtClose")
var evtCancel = wevtapi.NewProc("EvtCancel")
var evtOpenChannelEnum = wevtapi.NewProc("EvtOpenChannelEnum")
var evtNextChannelPath = wevtapi.NewProc("EvtNextChannelPath")
var evtOpenChannelConfig = wevtapi.NewProc("EvtOpenChannelConfig")
var evtGetChannelConfig = wevtapi.NewProc("EvtGetChannelConfigProperty")

func eventError(err error) evidence.Reason {
	switch {
	case errors.Is(err, windows.ERROR_ACCESS_DENIED), errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD):
		return evidence.Restricted
	case errors.Is(err, windows.ERROR_EVT_CHANNEL_NOT_FOUND), errors.Is(err, windows.ERROR_FILE_NOT_FOUND):
		return evidence.SourceAbsent
	case errors.Is(err, windows.ERROR_NOT_SUPPORTED), errors.Is(err, windows.ERROR_PROC_NOT_FOUND):
		return evidence.Unsupported
	case errors.Is(err, windows.ERROR_EVT_QUERY_RESULT_STALE):
		return evidence.Stale
	case errors.Is(err, windows.ERROR_TIMEOUT):
		return evidence.Timeout
	default:
		if reason := evidence.FromError(err); reason != evidence.Unknown {
			return reason
		}
		return evidence.Transient
	}
}

func discoverEventChannels(ctx context.Context) (found map[string]bool, total int, failure error) {
	found = map[string]bool{}
	if err := ctx.Err(); err != nil {
		return found, 0, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	handle, _, err := evtOpenChannelEnum.Call(0, 0)
	if handle == 0 {
		return found, 0, err
	}
	defer func() {
		if err := (nativeEventQuery{}).close(handle); failure == nil {
			failure = err
		}
	}()
	var buffer [1024]uint16
	for ; total < 2048; total++ {
		if ctx.Err() != nil {
			return found, total, ctx.Err()
		}
		var used uint32
		ok, _, err := evtNextChannelPath.Call(handle, uintptr(len(buffer)), uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&used)))
		if ok == 0 {
			if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
				return found, total, nil
			}
			return found, total, err
		}
		path := windows.UTF16ToString(buffer[:])
		for _, supported := range eventChannels {
			if strings.EqualFold(path, supported) {
				found[supported] = true
			}
		}
	}
	return found, total, evidence.Budget
}

func eventChannelEnabled(channel *uint16) (*bool, error) {
	for _, proc := range []*windows.LazyProc{evtOpenChannelConfig, evtGetChannelConfig, evtClose} {
		if err := proc.Find(); err != nil {
			return nil, evidence.Unsupported
		}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	handle, _, err := evtOpenChannelConfig.Call(0, uintptr(unsafe.Pointer(channel)), 0)
	if handle == 0 {
		return nil, err
	}
	// EVT_VARIANT with a scalar BOOL, count and type.
	var value [2]uint64
	var used uint32
	ok, _, err := evtGetChannelConfig.Call(handle, 0, 0, 16, uintptr(unsafe.Pointer(&value[0])), uintptr(unsafe.Pointer(&used)))
	closeErr := (nativeEventQuery{}).close(handle)
	if ok == 0 {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	const evtVarTypeBoolean = 13
	if used != 16 || value[1]>>32 != evtVarTypeBoolean {
		return nil, evidence.Malformed
	}
	enabled := uint32(value[0]) != 0
	return &enabled, nil
}

func copyEventBatch(batch evidence.EventBatch) evidence.EventBatch {
	batch.Channels = slices.Clone(batch.Channels)
	batch.Records = slices.Clone(batch.Records)
	return batch
}

func collectEventLog(ctx context.Context, profile eventProfile, publish func(evidence.EventBatch)) (evidence.EventBatch, error) {
	end := time.Now().UTC()
	batch := evidence.EventBatch{Version: 1, Source: eventLogSource, Collected: end,
		Window:  evidence.EventWindow{Profile: profile.name, Start: end.Add(-profile.window), End: end, Scope: eventLogScope},
		Records: []evidence.EventRecord{}}
	for _, channel := range eventChannels {
		batch.Channels = append(batch.Channels, evidence.EventChannel{Channel: channel, Limit: profile.limit, Reason: evidence.Unknown})
	}
	for _, proc := range []*windows.LazyProc{evtQuery, evtNext, evtRender, evtClose, evtCancel, evtOpenChannelEnum, evtNextChannelPath, evtOpenChannelConfig, evtGetChannelConfig} {
		if err := proc.Find(); err != nil {
			batch.DiscoveryReason = evidence.Unsupported
			for i := range batch.Channels {
				batch.Channels[i].Reason = evidence.Unsupported
			}
			return batch, evidence.Unsupported
		}
	}
	found, total, err := discoverEventChannels(ctx)
	batch.DiscoveryComplete = err == nil
	if err != nil {
		batch.DiscoveryReason = eventError(err)
	}
	batch.DiscoveredTotal, batch.UnsupportedDiscovered = total, total-len(found)
	hostname, _ := os.Hostname()
	for i := range batch.Channels {
		state := &batch.Channels[i]
		discovered := found[state.Channel]
		if discovered || batch.DiscoveryComplete {
			state.Discovered = &discovered
		}
	}
	publishProgress := func() {
		batch.Collected = time.Now().UTC()
		publish(copyEventBatch(batch))
	}
	publishProgress()
	seen := map[string]bool{}
	var failure error
	for i := range batch.Channels {
		state := &batch.Channels[i]
		if ctx.Err() != nil {
			state.Reason = eventError(ctx.Err())
		} else {
			channel := windows.StringToUTF16Ptr(state.Channel)
			var configErr error
			state.Enabled, configErr = eventChannelEnabled(channel)
			if configErr != nil {
				state.ConfigurationReason = eventError(configErr)
			}
			channelCtx, cancel := context.WithTimeout(ctx, 1100*time.Millisecond)
			queryEvents(channelCtx, channel, batch.Window, state, hostname, func(record evidence.EventRecord) {
				if retainEvent(&batch.Records, seen, record) {
					state.Count++
				}
			}, publishProgress)
			cancel()
		}
		if state.Reason.Valid() && (failure == nil || state.Channel != "Security") {
			failure = state.Reason
		}
		publishProgress()
	}
	if failure == nil && batch.DiscoveryReason.Valid() {
		failure = batch.DiscoveryReason
	}
	return batch, failure
}

func eventXPath(channel string, window evidence.EventWindow) string {
	filter := ""
	if window.Scope == legacyEventScope {
		filter = "(Level=1 or Level=2) and "
	}
	if channel == "Security" {
		filter = "Provider[@Name='Microsoft-Windows-Security-Auditing'] and EventID=4688 and "
	}
	return fmt.Sprintf("*[System[%sTimeCreated[@SystemTime >= '%s' and @SystemTime <= '%s']]]",
		filter, eventQueryTime(window.Start), eventQueryTime(window.End))
}

func eventQueryTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.0000000Z")
}

func queryEvents(ctx context.Context, channel *uint16, window evidence.EventWindow, state *evidence.EventChannel, hostname string,
	add func(evidence.EventRecord), publish func()) {
	queryEventScope(ctx, channel, window, state, hostname, eventXPath(state.Channel, window), normalizeEvent, add, publish)
}

func queryEventScope(ctx context.Context, channel *uint16, window evidence.EventWindow, state *evidence.EventChannel, hostname, filter string,
	parse func(string, string, string, time.Time) (evidence.EventRecord, error), add func(evidence.EventRecord), publish func()) {
	for _, proc := range []*windows.LazyProc{evtQuery, evtNext, evtRender, evtClose, evtCancel} {
		if err := proc.Find(); err != nil {
			state.Reason = evidence.Unsupported
			return
		}
	}
	// The query and its event handles stay on the creating Windows thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	readEventQuery(ctx, nativeEventQuery{}, channel, window, state, hostname, filter, parse, add, publish)
}

type eventQueryAPI interface {
	open(*uint16, string) (uintptr, error)
	next(uintptr) (uintptr, error)
	render(uintptr) (string, error)
	close(uintptr) error
	cancel(uintptr)
}

type nativeEventQuery struct{}

func (nativeEventQuery) open(channel *uint16, filter string) (uintptr, error) {
	query := windows.StringToUTF16Ptr(filter)
	const queryChannelReverse = 0x201
	handle, _, err := evtQuery.Call(0, uintptr(unsafe.Pointer(channel)), uintptr(unsafe.Pointer(query)), queryChannelReverse)
	if handle == 0 {
		return 0, err
	}
	return handle, nil
}

func (nativeEventQuery) next(handle uintptr) (uintptr, error) {
	var event uintptr
	var returned uint32
	ok, _, err := evtNext.Call(handle, 1, uintptr(unsafe.Pointer(&event)), 75, 0, uintptr(unsafe.Pointer(&returned)))
	if ok == 0 {
		return event, err
	}
	if returned != 1 || event == 0 {
		return event, evidence.Malformed
	}
	return event, nil
}

func (nativeEventQuery) close(handle uintptr) error {
	ok, _, err := evtClose.Call(handle)
	if ok == 0 {
		return err
	}
	return nil
}

func (nativeEventQuery) cancel(handle uintptr) { evtCancel.Call(handle) }

func eventQueryFailure(state *evidence.EventChannel, err error) {
	state.Complete = false
	state.Reason, state.Native = eventError(err), evidence.Code(err, "win32")
	if state.Reason == evidence.Restricted {
		inaccessible := false
		state.Accessible = &inaccessible
	}
}

func readEventQuery(ctx context.Context, api eventQueryAPI, channel *uint16, window evidence.EventWindow, state *evidence.EventChannel, hostname, filter string,
	parse func(string, string, string, time.Time) (evidence.EventRecord, error), add func(evidence.EventRecord), publish func()) {
	state.Reason = ""
	if state.Enabled != nil && !*state.Enabled {
		state.Reason = evidence.Disabled
		return
	}
	if ctx.Err() != nil {
		state.Reason = eventError(ctx.Err())
		return
	}
	handle, err := api.open(channel, filter)
	if err != nil {
		eventQueryFailure(state, err)
		return
	}
	defer func() {
		if err := api.close(handle); err != nil && (state.Reason == "" || state.Reason == evidence.Budget) {
			eventQueryFailure(state, err)
		}
	}()
	// EvtCancel may interrupt EvtNext from another thread. Wait for the
	// callback before releasing the handle to avoid cancellation after reuse.
	canceled := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		api.cancel(handle)
		close(canceled)
	})
	defer func() {
		if !stop() {
			<-canceled
		}
	}()
	accessible := true
	state.Accessible = &accessible
	for rows := 0; rows <= state.Limit; {
		if ctx.Err() != nil {
			state.Reason = eventError(ctx.Err())
			return
		}
		event, err := api.next(handle)
		if err != nil {
			if event != 0 {
				if closeErr := api.close(event); closeErr != nil {
					eventQueryFailure(state, closeErr)
					return
				}
			}
			switch {
			case ctx.Err() != nil:
				state.Reason = eventError(ctx.Err())
			case errors.Is(err, windows.ERROR_NO_MORE_ITEMS):
				state.Queried, state.Complete = true, state.Malformed == 0
				if state.Malformed > 0 {
					state.Reason = evidence.Malformed
				}
			case errors.Is(err, windows.ERROR_TIMEOUT):
				continue
			default:
				eventQueryFailure(state, err)
			}
			return
		}
		state.Queried = true
		if rows == state.Limit {
			if err := api.close(event); err != nil {
				eventQueryFailure(state, err)
				return
			}
			state.Truncated, state.Reason = true, evidence.Budget
			return
		}
		raw, err := api.render(event)
		if closeErr := api.close(event); closeErr != nil {
			eventQueryFailure(state, closeErr)
			return
		}
		if err != nil && !errors.Is(err, evidence.Malformed) {
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			eventQueryFailure(state, err)
			return
		}
		var record evidence.EventRecord
		if err == nil {
			record, err = parse(raw, state.Channel, hostname, time.Now().UTC())
		}
		if err != nil || record.Created.Before(window.Start.Truncate(100*time.Nanosecond)) ||
			record.Created.After(window.End) {
			state.Malformed++
		} else {
			add(record)
		}
		rows++
		if rows%8 == 0 {
			publish()
		}
	}
}

func (nativeEventQuery) render(handle uintptr) (string, error) {
	var needed, props uint32
	const xmlFlag = 1
	ok, _, err := evtRender.Call(0, handle, xmlFlag, 0, 0, uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&props)))
	if ok != 0 {
		return "", evidence.Malformed
	}
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return "", err
	}
	if needed < 2 || needed > maxEventXML || needed%2 != 0 {
		return "", evidence.Malformed
	}
	buffer := make([]uint16, needed/2)
	ok, _, err = evtRender.Call(0, handle, xmlFlag, uintptr(needed), uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&props)))
	if ok == 0 {
		return "", err
	}
	if needed < 2 || needed%2 != 0 || needed/2 > uint32(len(buffer)) || buffer[needed/2-1] != 0 {
		return "", evidence.Malformed
	}
	return windows.UTF16ToString(buffer[:needed/2]), nil
}

type eventXML struct {
	XMLName xml.Name `xml:"http://schemas.microsoft.com/win/2004/08/events/event Event"`
	System  struct {
		Provider struct {
			Name string `xml:"Name,attr"`
			GUID string `xml:"Guid,attr"`
		}
		ID       uint32 `xml:"EventID"`
		Version  *uint8
		Level    *uint8
		Opcode   *uint8
		Task     *uint16
		Keywords string
		RecordID uint64 `xml:"EventRecordID"`
		Channel  string
		Computer string
		Time     struct {
			Created time.Time `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
		Execution struct {
			PID *uint32 `xml:"ProcessID,attr"`
			TID *uint32 `xml:"ThreadID,attr"`
		}
		Correlation struct {
			Activity string `xml:"ActivityID,attr"`
			Related  string `xml:"RelatedActivityID,attr"`
		}
	}
	Fields []struct {
		Name  string `xml:"Name,attr"`
		Value string `xml:",chardata"`
	} `xml:"EventData>Data"`
}

func safeGUID(value string) string {
	if len(value) != 38 {
		return ""
	}
	guid, err := windows.GUIDFromString(value)
	if err != nil || guid == (windows.GUID{}) {
		return ""
	}
	return guid.String()
}

func normalizeEvent(raw, channel, hostname string, observed time.Time) (evidence.EventRecord, error) {
	var values eventXML
	if err := xml.Unmarshal([]byte(raw), &values); err != nil {
		return evidence.EventRecord{}, err
	}
	s := values.System
	if s.RecordID == 0 || !strings.EqualFold(s.Channel, channel) || s.Time.Created.IsZero() ||
		strings.TrimSpace(s.Computer) == "" || strings.TrimSpace(s.Provider.Name) == "" || len(s.Provider.Name) > 256 {
		return evidence.EventRecord{}, evidence.Malformed
	}
	keywords := ""
	if value, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(s.Keywords), "0x"), 16, 64); s.Keywords != "" && err == nil {
		keywords = fmt.Sprintf("0x%x", value)
	}
	r := evidence.EventRecord{Channel: channel, Provider: s.Provider.Name, ProviderGUID: safeGUID(s.Provider.GUID),
		ID: s.ID, Version: s.Version, Level: s.Level, Opcode: s.Opcode, Task: s.Task, Keywords: keywords,
		RecordID: s.RecordID, Created: s.Time.Created.UTC(), Observed: observed.UTC(), Origin: evidence.EventOrigin(s.Computer),
		LocalOrigin: strings.EqualFold(s.Computer, hostname), ExecutionPID: s.Execution.PID, ExecutionTID: s.Execution.TID,
		Activity: safeGUID(s.Correlation.Activity), RelatedActivity: safeGUID(s.Correlation.Related), Parsing: "system_metadata"}
	switch {
	case channel == "System" && r.Provider == "Microsoft-Windows-Kernel-Power" &&
		strings.EqualFold(r.ProviderGUID, "{331C3B3A-2005-44C2-AC5E-77220C37D6B4}") && r.ID == 41:
		r.Interpretation = "unclean_restart_reported"
		r.Data = numericEventData(values, "BugcheckCode", 10)
	case channel == "Security" && r.Provider == "Microsoft-Windows-Security-Auditing" &&
		strings.EqualFold(r.ProviderGUID, "{54849625-5478-4994-A5BA-3E3B0328C30D}") &&
		r.ID == 4688 && r.Version != nil && *r.Version <= 2:
		r.Interpretation = "process_created"
		r.Data = numericEventData(values, "NewProcessId", 16)
	}
	if r.Interpretation != "" {
		r.Parsing = "known_header"
		if len(r.Data) != 0 {
			r.Parsing = "allowlisted_data"
		}
	}
	r.UninterpretedFields = len(values.Fields) - len(r.Data)
	r.Identity = r.Key()
	return r, nil
}

func numericEventData(event eventXML, key string, base int) map[string]uint32 {
	var values map[string]uint32
	for _, field := range event.Fields {
		if field.Name != key {
			continue
		}
		if values != nil {
			return nil
		}
		text := strings.TrimSpace(field.Value)
		if base == 16 {
			if !strings.HasPrefix(strings.ToLower(text), "0x") {
				return nil
			}
			text = text[2:]
		}
		value, err := strconv.ParseUint(text, base, 32)
		if err != nil {
			return nil
		}
		values = map[string]uint32{key: uint32(value)}
	}
	return values
}

func retainEvent(records *[]evidence.EventRecord, seen map[string]bool, record evidence.EventRecord) bool {
	if seen[record.Identity] {
		return false
	}
	seen[record.Identity] = true
	*records = append(*records, record)
	return true
}
