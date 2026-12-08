// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"nacht/internal/app"
	"nacht/internal/report"
	"nacht/internal/scan"
)

type intelligence struct {
	profile                        int
	duration                       time.Duration
	checks                         []scan.Check
	scope                          []string
	picking                        bool
	results                        bool
	legacyChecks                   bool
	feed                           <-chan scanEvent
	cancel                         context.CancelFunc
	progress                       scan.Progress
	started                        time.Time
	last                           scan.Record
	records                        map[scan.Profile]scan.Record
	entries                        []report.Entry
	findings                       []scan.Finding
	severity, confidence, category int
	findingsQuery                  string
	format                         int
	compareID                      string
	analysisState
	historyLoaded, historyLoading bool
}

var scanNames = []string{"Quick Check", "Full System Audit", "Security Review", "Performance Audit", "Network Audit", "Startup Audit", "Custom Scan"}
var scanDescriptions = []string{"Host, hardware, storage and provider health", "Windows configuration, inventory and diagnostics",
	"Startup, executables, policy and connections", "Observe CPU, memory, GPU, processes and disks",
	"Inspect local adapters, routes and endpoints", "Inspect automatic launch entries", "Choose individual checks"}
var severityOptions = []string{"any", "info", "low", "medium", "high", "critical"}
var confidenceOptions = []string{"any", "low", "medium", "high"}
var categoryOptions = []string{"any", "startup", "process", "file", "driver", "network", "configuration"}
var exportFormats = []string{"html", "json", "markdown", "txt"}

func moduleOrder() []int {
	return []int{system, diagnostics, securityTab, processTable, storage, networkTab, startupTab,
		hardwareTab, providersTab, reportsTab, settingsTab, services, analysisTab}
}

func newIntelligence(a *app.App) intelligence {
	state := intelligence{duration: 30 * time.Second, records: map[scan.Profile]scan.Record{}}
	if a.Settings.Scans == nil {
		return state
	}
	state.duration = time.Duration(a.Settings.Scans.Performance.Seconds) * time.Second
	if index := slices.Index(scan.Profiles(), scan.Profile(a.Settings.Scans.DefaultProfile)); index >= 0 {
		state.profile = index
	}
	if index := slices.Index(exportFormats, a.Settings.Reports.Format); index >= 0 {
		state.format = index
	}
	if engine, err := a.Scans(); err == nil {
		state.checks = engine.ExtendedChecks()
	}
	return state
}

func (m *model) openModule(tab int) tea.Cmd {
	m.tab, m.cursor, m.offset, m.notice = tab, 0, 0, ""
	m.trackSelection = false
	if tab == system {
		m.revealDashboardFocus()
	}
	if tab == diagnostics && !m.intelligence.results && !m.intelligence.picking {
		m.cursor = m.intelligence.profile
	}
	if tab == analysisTab {
		return m.loadAnalysis()
	}
	if tab == securityTab || tab == reportsTab {
		return m.loadHistory(false)
	}
	return m.refreshTab(false)
}

type scanEvent struct {
	progress scan.Progress
	record   scan.Record
	analysis *analysisCompletion
	err      error
	done     bool
}
type historyMsg struct {
	items    []report.Entry
	findings []scan.Finding
	err      error
}
type historyDetailMsg struct {
	id    uint64
	title string
	rows  []string
	err   error
}
type intelligenceNotice struct {
	text string
	err  error
}

func (m model) awaitScan() tea.Cmd {
	return func() tea.Msg {
		select {
		case item := <-m.intelligence.feed:
			return item
		case <-m.ctx.Done():
			return nil
		}
	}
}

func (m *model) startScan(profile scan.Profile, groups []string) tea.Cmd {
	s := &m.intelligence
	if s.feed != nil {
		m.notice, m.noticeError = "A scan is already running", true
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	feed := make(chan scanEvent, 16)
	duration, appInstance, parent := s.duration, m.app, m.ctx
	s.feed, s.cancel, s.started = feed, cancel, time.Now()
	s.progress = scan.Progress{Profile: profile, Phase: "QUEUED"}
	s.picking = false
	if m.tab == diagnostics {
		s.results = true
	}
	m.cursor, m.offset, m.notice = 0, 0, ""
	run := func() tea.Msg {
		defer cancel()
		record, err := appInstance.ScanAndStore(ctx, scan.Request{Profile: profile, Scope: groups, Input: scan.Input{Duration: duration, Extended: true}},
			func(p scan.Progress) {
				select {
				case feed <- scanEvent{progress: p}:
				default:
				}
			})
		select {
		case feed <- scanEvent{record: record, err: err, done: true}:
		case <-parent.Done():
		}
		return nil
	}
	return tea.Batch(run, m.awaitScan())
}

func (m *model) loadHistory(force bool) tea.Cmd {
	s := &m.intelligence
	if m.app.Settings.Scans == nil || s.historyLoading || s.historyLoaded && !force {
		return nil
	}
	s.historyLoading = true
	store := m.app.Reports()
	return func() tea.Msg {
		items, err := store.List()
		if err != nil {
			return historyMsg{items: items, err: err}
		}
		findings, err := store.SecurityFindings()
		return historyMsg{items, findings, err}
	}
}

func (m *model) applyIntelligence(message tea.Msg) (bool, tea.Cmd) {
	if handled, cmd := m.applyAnalysis(message); handled {
		return true, cmd
	}
	s := &m.intelligence
	switch msg := message.(type) {
	case scanEvent:
		if !msg.done {
			s.progress = msg.progress
			return true, m.awaitScan()
		}
		s.feed, s.cancel = nil, nil
		if msg.record.ID != "" {
			s.last, s.records[msg.record.Profile] = msg.record, msg.record
			if msg.record.Profile == scan.Security {
				s.findings = msg.record.Findings
			}
		}
		if msg.err != nil {
			m.notice, m.noticeError = msg.err.Error(), true
			if msg.record.Canceled {
				m.notice, m.noticeError = "Scan interrupted. Completed checks are available.", false
			}
			if msg.record.ID == "" {
				s.results = false
			}
		} else {
			m.notice, m.noticeError = fmt.Sprintf("%s · %d findings", msg.record.Status, len(msg.record.Findings)), false
		}
		return true, m.loadHistory(true)
	case historyMsg:
		s.historyLoaded, s.historyLoading = true, false
		s.entries = msg.items
		if msg.err == nil {
			s.findings = msg.findings
		}
		if msg.err != nil && (m.tab == reportsTab || m.tab == securityTab) {
			m.notice, m.noticeError = msg.err.Error(), true
		}
	case intelligenceNotice:
		m.notice, m.noticeError = msg.text, false
		if msg.err != nil {
			m.notice, m.noticeError = msg.err.Error(), true
		}
	case historyDetailMsg:
		if m.inspectID == msg.id && m.detailTitle != "" {
			m.detailTitle, m.detail = msg.title, msg.rows
			if msg.err != nil {
				m.detail = []string{msg.err.Error()}
			}
		}
	default:
		return false, nil
	}
	return true, nil
}

func (m *model) intelligenceKey(key string) (bool, tea.Cmd) {
	s := &m.intelligence
	if s.feed != nil && (key == "ctrl+c" || key == "q" && m.detailTitle == "") {
		s.cancel()
		m.notice, m.noticeError = "Cancelling scan…", false
		return true, nil
	}
	if m.searching {
		if m.tab == securityTab && (key == "enter" || key == "esc") {
			s.findingsQuery = m.query.Value()
			if key == "esc" {
				s.findingsQuery = ""
			}
			m.query.Reset()
			m.query.Prompt, m.query.Placeholder = "/ ", "Process name"
		}
		return false, nil
	}
	if m.detailTitle == "Selected scan scope" && key == "enter" {
		m.detailTitle, m.detail = "", nil
		return true, m.startScan(scan.Custom, slices.Clone(s.scope))
	}
	if m.help || m.detailTitle != "" {
		return false, nil
	}
	if m.tab == system {
		switch key {
		case "f5", "f6":
			profile := scan.Quick
			if key == "f6" {
				profile = scan.Full
			}
			m.openModule(diagnostics)
			return true, m.startScan(profile, nil)
		case "f7":
			return true, m.openModule(securityTab)
		case "f8":
			return true, m.openModule(providersTab)
		}
	}
	switch m.tab {
	case analysisTab:
		return m.analysisKey(key)
	case diagnostics:
		return m.diagnosticKey(key)
	case securityTab:
		switch key {
		case "r":
			return true, m.startScan(scan.Security, nil)
		case "p":
			var rows []string
			for _, check := range []string{"security.protection", "security.platform"} {
				rows = append(rows, windowsIntelligenceRows(m.latestDiagnostic(check), check)...)
			}
			if len(rows) == 0 {
				rows = []string{"Run a Security or Full scan to inspect local protection states."}
			}
			m.detailTitle, m.detail, m.offset = "SECURITY POSTURE", rows, 0
			return true, nil
		case "s":
			s.severity = (s.severity + 1) % len(severityOptions)
		case "c":
			s.confidence = (s.confidence + 1) % len(confidenceOptions)
		case "g":
			s.category = (s.category + 1) % len(categoryOptions)
		case "/":
			m.searching = true
			m.query.Placeholder = "Finding title or object"
			m.query.SetValue(s.findingsQuery)
			return true, m.query.Focus()
		case "enter", "m":
			findings := m.filteredFindings()
			if m.cursor >= len(findings) {
				return true, nil
			}
			f := findings[m.cursor]
			store, ctx := m.app.Reports(), m.ctx
			if key == "m" {
				return true, func() tea.Msg { return intelligenceNotice{"Finding marked reviewed", store.Review(ctx, f.ID)} }
			}
			return true, m.readDetail(f.Title, func() ([]string, error) {
				rows := findingDetails(f)
				reviewed, err := store.Reviewed(f.ID)
				if !reviewed.IsZero() {
					rows = append(rows, "Reviewed "+reviewed.Local().Format(time.RFC3339))
				}
				return rows, err
			})
		default:
			return false, nil
		}
		m.cursor = 0
		return true, nil
	case networkTab, startupTab:
		profile := scan.Network
		if m.tab == startupTab {
			profile = scan.Startup
		}
		record := s.records[profile]
		if key == "r" || key == "enter" && record.ID == "" {
			return true, m.startScan(profile, nil)
		}
		if key == "enter" {
			m.inspectCheck(record)
			return true, nil
		}
		if key == "e" {
			return true, m.exportRecord(record)
		}
	case hardwareTab:
		if key == "r" {
			return true, m.refreshHardware(true)
		}
		if key == "enter" {
			groups := m.hardwareSections()
			if m.cursor < len(groups) {
				m.detailTitle, m.detail = groups[m.cursor].title, groups[m.cursor].details
				m.hardware.detailKey = groups[m.cursor].key
				m.offset = 0
			}
			return true, nil
		}
	case providersTab:
		if key == "enter" {
			m.inspectCapability()
			return true, nil
		}
		if key == "r" {
			return true, m.discover(true)
		}
	case reportsTab:
		if key == "r" {
			return true, m.loadHistory(true)
		}
		if key == "f" {
			s.format = (s.format + 1) % len(exportFormats)
			return true, nil
		}
		if key == "enter" || key == "e" || key == "v" {
			if m.cursor >= len(s.entries) {
				return true, nil
			}
			entry := s.entries[m.cursor]
			store := m.app.Reports()
			if key == "e" {
				format := exportFormats[s.format]
				return true, func() tea.Msg {
					r, err := store.Load(entry.ID)
					if err != nil {
						return intelligenceNotice{"", err}
					}
					path, err := store.Export(r, format)
					return intelligenceNotice{"Exported " + path, err}
				}
			}
			if key == "v" {
				if s.compareID == "" || s.compareID == entry.ID {
					s.compareID, m.notice, m.noticeError = entry.ID, "Choose another scan and press v to compare", false
					return true, nil
				}
				from := s.compareID
				s.compareID = ""
				return true, m.readDetail("Scan comparison", func() ([]string, error) {
					a, err := store.Load(from)
					if err != nil {
						return nil, err
					}
					b, err := store.Load(entry.ID)
					if err != nil {
						return nil, err
					}
					return jsonLines(report.Compare(a, b)), nil
				})
			}
			return true, m.readDetail("Saved "+string(entry.Profile)+" scan", func() ([]string, error) {
				envelope, err := store.LoadEvidence(entry.ID)
				if err != nil {
					return nil, err
				}
				r := envelope.Record
				r.Extended = &envelope.Snapshot
				var rows []string
				rows = append(rows, r.ID, r.Status, r.Started.Local().Format(time.RFC3339), "")
				for _, c := range r.Checks {
					rows = append(rows, c.Name)
					rows = append(rows, checkCoverageRows(r, c.CheckID)...)
					rows = append(rows, checkDetails(c)...)
					rows = append(rows, "")
				}
				for _, f := range r.Findings {
					rows = append(rows, f.Title)
					rows = append(rows, findingDetails(f)...)
					rows = append(rows, "")
				}
				return rows, nil
			})
		}
	}
	return false, nil
}

func (m *model) diagnosticKey(key string) (bool, tea.Cmd) {
	s := &m.intelligence
	switch key {
	case "c":
		m.capabilityMode, m.cursor = !m.capabilityMode, 0
		s.legacyChecks = !m.capabilityMode
		if !m.capabilityMode {
			return true, m.refreshTab(true)
		}
		return true, nil
	case "d":
		s.legacyChecks, m.capabilityMode, m.cursor = !s.legacyChecks, false, 0
		if s.legacyChecks {
			return true, m.refreshTab(true)
		}
		return true, nil
	case "esc":
		if s.picking || s.results {
			s.picking, s.results, m.cursor = false, false, s.profile
			return true, nil
		}
	}
	if s.legacyChecks || m.capabilityMode {
		return false, nil
	}
	switch key {
	case "enter":
		if s.picking {
			if m.cursor >= len(s.checks) {
				return true, nil
			}
			id := s.checks[m.cursor].ID
			at := slices.Index(s.scope, id)
			if at >= 0 {
				s.scope = slices.Delete(slices.Clone(s.scope), at, at+1)
			} else {
				s.scope = append(slices.Clone(s.scope), id)
			}
			return true, nil
		}
		if s.results {
			m.inspectCheck(s.last)
			return true, nil
		}
		profiles := scan.Profiles()
		s.profile = min(m.cursor, len(profiles)-1)
		if profiles[s.profile] == scan.Custom {
			s.picking, m.cursor = true, 0
			return true, nil
		}
		return true, m.startScan(profiles[s.profile], nil)
	case "r":
		if s.picking {
			if len(s.scope) == 0 {
				m.notice, m.noticeError = "Select at least one check", true
				return true, nil
			}
			m.detailTitle, m.detail, m.offset = "Selected scan scope", []string{"Press Enter to run these checks or Esc to edit.", ""}, 0
			for _, c := range s.checks {
				if slices.Contains(s.scope, c.ID) {
					m.detail = append(m.detail, c.Name+" · "+c.ID)
				}
			}
			return true, nil
		}
		if s.results && s.feed == nil && s.last.ID != "" {
			scope := []string(nil)
			if s.last.Profile == scan.Custom {
				for _, c := range s.last.Checks {
					scope = append(scope, c.CheckID)
				}
			}
			return true, m.startScan(s.last.Profile, scope)
		}
	case "+", "=", "-":
		step := 5 * time.Second
		if key == "-" {
			step = -step
		}
		s.duration = max(time.Second, min(10*time.Minute, s.duration+step))
		return true, nil
	case "e":
		if s.results {
			return true, m.exportRecord(s.last)
		}
	}
	return false, nil
}

func (m *model) inspectCheck(record scan.Record) {
	if m.intelligence.feed != nil && m.tab == diagnostics || m.cursor >= len(record.Checks) {
		return
	}
	check := record.Checks[m.cursor]
	m.detailTitle, m.detail = check.Name, append(checkCoverageRows(record, check.CheckID), checkDetails(check)...)
	for _, id := range check.FindingIDs {
		for _, finding := range record.Findings {
			if id == finding.ID {
				m.detail = append(m.detail, "", finding.Title)
				m.detail = append(m.detail, findingDetails(finding)...)
			}
		}
	}
}

func checkDetails(c scan.Result) []string {
	rows := []string{string(c.Status) + " · " + c.Summary, c.Description, fmt.Sprintf("Duration %d ms", c.DurationMS)}
	if c.Error != "" {
		rows = append(rows, c.Error)
	}
	if c.Recommendation != "" {
		rows = append(rows, c.Recommendation)
	}
	for _, e := range c.Evidence {
		rows = append(rows, e.Source+"  "+e.Object+"  "+e.Value)
	}
	if c.Data != nil {
		rows = append(rows, "")
		rows = append(rows, jsonLines(c.Data)...)
	}
	return rows
}

func findingDetails(f scan.Finding) []string {
	rows := []string{f.Entity, f.Severity + " severity · " + f.Confidence + " confidence · " + f.Category,
		f.ID + " · " + f.RuleID + " · " + f.Lifecycle, f.Description, f.Recommendation,
		"First seen " + f.FirstSeen.Local().Format(time.RFC3339), "Last seen " + f.LastSeen.Local().Format(time.RFC3339)}
	for _, e := range f.Evidence {
		rows = append(rows, e.Source+"  "+e.Object+"  "+e.Value+"  "+e.ObservedAt.Local().Format(time.RFC3339))
	}
	return rows
}

func jsonLines(value any) []string {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return []string{err.Error()}
	}
	rows := strings.Split(string(raw), "\n")
	if len(rows) > 600 {
		rows = append(rows[:600], "More data is available in the exported report.")
	}
	return rows
}

func (m *model) readDetail(title string, load func() ([]string, error)) tea.Cmd {
	m.detailTitle, m.detail, m.offset = title, []string{"Loading…"}, 0
	m.inspectID++
	id := m.inspectID
	return func() tea.Msg { rows, err := load(); return historyDetailMsg{id, title, rows, err} }
}

func (m model) exportRecord(r scan.Record) tea.Cmd {
	if r.ID == "" {
		return nil
	}
	store, format := m.app.Reports(), exportFormats[m.intelligence.format]
	return func() tea.Msg {
		path, err := store.Export(r, format)
		return intelligenceNotice{"Exported " + path, err}
	}
}

func (m model) filteredFindings() []scan.Finding {
	s := m.intelligence
	severity, confidence, category := severityOptions[s.severity], confidenceOptions[s.confidence], categoryOptions[s.category]
	query := strings.ToLower(s.findingsQuery)
	if m.searching && m.tab == securityTab {
		query = strings.ToLower(m.query.Value())
	}
	var findings []scan.Finding
	for _, f := range s.findings {
		if severity != "any" && f.Severity != severity || confidence != "any" && f.Confidence != confidence || category != "any" && f.Category != category {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(f.Title+" "+f.Entity+" "+f.ID), query) {
			continue
		}
		findings = append(findings, f)
	}
	return findings
}
