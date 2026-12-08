// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"nacht/internal/display"
	"nacht/internal/evidence"
	"nacht/internal/scan"
)

func (m model) intelligenceCount() (int, bool) {
	s := m.intelligence
	switch m.tab {
	case diagnostics:
		if s.legacyChecks || m.capabilityMode {
			return 0, false
		}
		if s.picking {
			return len(s.checks), true
		}
		if s.results {
			return len(s.last.Checks), true
		}
		return len(scanNames), true
	case securityTab:
		return len(m.filteredFindings()), true
	case networkTab:
		return len(s.records[scan.Network].Checks), true
	case startupTab:
		return len(s.records[scan.Startup].Checks), true
	case hardwareTab:
		return len(m.hardwareSections()), true
	case providersTab:
		return len(m.capabilities), true
	case reportsTab:
		return len(s.entries), true
	case analysisTab:
		return m.analysisCount(), true
	case settingsTab:
		return len(m.settingsRows()) - 1, true
	default:
		return 0, false
	}
}

func (m model) intelligenceRows() ([]string, bool) {
	s := m.intelligence
	switch m.tab {
	case diagnostics:
		if s.legacyChecks || m.capabilityMode {
			return nil, false
		}
		if s.feed != nil {
			return m.scanProgressRows(), true
		}
		if s.picking {
			rows := m.tableWindow("CUSTOM SCAN", fmt.Sprintf("%d selected", len(s.scope)), "CHECK  SCOPE", "No checks registered", len(s.checks), func(i int) string {
				c := s.checks[i]
				mark := "[ ]"
				if slices.Contains(s.scope, c.ID) {
					mark = accent.Render("[x]")
				}
				if m.layout().width < 44 {
					return mark + " " + c.Name
				}
				return mark + " " + pad(c.Name, 31) + " " + muted.Render(c.ID)
			})
			if len(rows) >= m.pageHeight() && len(s.scope) > 0 && m.pageHeight() >= 4 {
				var selected []string
				for _, c := range s.checks {
					if slices.Contains(s.scope, c.ID) {
						selected = append(selected, c.Name)
					}
				}
				rows[len(rows)-1] = muted.Render("Selected · " + strings.Join(selected, ", "))
			}
			return rows, true
		}
		if s.results {
			return m.scanResultRows(s.last, "SCAN RESULTS"), true
		}
		return m.tableWindow("SCAN PROFILES", "Read-only", "PROFILE  SCOPE", "No profiles", len(scanNames), func(i int) string {
			if m.layout().width < 54 {
				return scanNames[i]
			}
			description := scanDescriptions[i]
			if i == 3 {
				description += " · " + s.duration.String()
			}
			return pad(scanNames[i], 22) + "  " + muted.Render(description)
		}), true
	case securityTab:
		if s.feed != nil && s.progress.Profile == scan.Security {
			return m.scanProgressRows(), true
		}
		values := m.filteredFindings()
		caption := fmt.Sprintf("%d of %d · severity %s · confidence %s · category %s", len(values), len(s.findings), severityOptions[s.severity],
			confidenceOptions[s.confidence], categoryOptions[s.category])
		if s.historyLoading && len(s.findings) == 0 {
			return []string{section("SECURITY", ""), muted.Render("Reading local findings…")}, true
		}
		empty := "No matching findings. Press r to run a review."
		if len(s.findings) == 0 {
			empty = "No findings recorded. Press r to run a review."
		}
		return m.tableWindow("SECURITY", caption, "SEVERITY  CONFIDENCE  FINDING", empty, len(values), func(i int) string {
			f := values[i]
			severity := findingStyle(f.Severity).Render(pad(strings.ToUpper(f.Severity), 8))
			if m.layout().width < 55 {
				return severity + " " + display.Clean(f.Title)
			}
			return severity + " " + muted.Render(pad(strings.ToUpper(f.Confidence), 10)) + " " + display.Clean(f.Title) + " · " + display.Clean(f.Entity)
		}), true
	case networkTab, startupTab:
		profile, title := scan.Network, "NETWORK"
		if m.tab == startupTab {
			profile, title = scan.Startup, "STARTUP"
		}
		if s.feed != nil && s.progress.Profile == profile {
			return m.scanProgressRows(), true
		}
		r := s.records[profile]
		if r.ID == "" {
			return []string{section(title, ""), muted.Render("Press Enter to collect this inventory.")}, true
		}
		return m.scanResultRows(r, title), true
	case hardwareTab:
		sections := m.hardwareSections()
		return m.tableWindow("HARDWARE", m.hardware.caption(), "COMPONENT  CURRENT READINGS", "Waiting for hardware data", len(sections), func(i int) string {
			width := m.layout().width
			label := min(56, max(20, width*47/100))
			return pad(display.Clean(sections[i].title), label) + " " + muted.Render(clip(sections[i].summary, max(1, width-label-4)))
		}), true
	case providersTab:
		return m.capabilityRows(), true
	case reportsTab:
		caption := fmt.Sprintf("%d scans · export %s", len(s.entries), exportFormats[s.format])
		if s.compareID != "" {
			caption = "Compare · choose the second scan"
		}
		if s.historyLoading && len(s.entries) == 0 {
			return []string{section("REPORTS", ""), muted.Render("Reading local scan history…")}, true
		}
		return m.tableWindow("REPORTS", caption, "PROFILE      RESULT      STARTED              FINDINGS", "No reports yet. Run a scan in Diagnostics.", len(s.entries), func(i int) string {
			e := s.entries[i]
			row := pad(string(e.Profile), 12) + " " + pad(e.Status, 11)
			if m.layout().width >= 54 {
				row += " " + e.Started.Local().Format("2006-01-02 15:04:05") + fmt.Sprintf("  %d", e.Summary.Findings)
			}
			return row
		}), true
	case analysisTab:
		return m.analysisRows(), true
	case settingsTab:
		rows := m.settingsRows()
		return m.tableWindow("LOCAL SETTINGS", "TOML", "SETTING", "No local settings", len(rows)-1, func(i int) string { return rows[i+1] }), true
	default:
		return nil, false
	}
}

func (m model) scanProgressRows() []string {
	s := m.intelligence
	p := s.progress
	title := strings.ToUpper(string(p.Profile)) + " SCAN"
	elapsed := time.Since(s.started).Round(time.Second)
	line := fmt.Sprintf("%d/%d checks  %s  %d warnings", p.Completed, p.Total, elapsed, p.Warnings)
	if m.layout().width < 34 {
		line = fmt.Sprintf("%d/%d checks · %s", p.Completed, p.Total, elapsed)
	}
	rows := []string{section(title, ""), accent.Render(line)}
	if p.CheckID != "" {
		name := p.CheckID
		for _, c := range s.checks {
			if c.ID == p.CheckID {
				name = c.Name
				break
			}
		}
		rows = append(rows, display.Clean(name)+"  "+muted.Render(string(p.Status)))
	} else {
		rows = append(rows, muted.Render(p.Phase))
	}
	if m.pageHeight() < 3 {
		return rows[1:]
	}
	return rows
}

func (m model) scanResultRows(r scan.Record, title string) []string {
	wide := m.layout().width >= 112 && m.pageHeight() >= 12 && len(r.Checks) > 0
	caption := fmt.Sprintf("%s · %d findings", r.Status, len(r.Findings))
	if r.Extended != nil && r.Extended.Coverage != nil {
		counts := r.Extended.Coverage.Checks
		caption += fmt.Sprintf(" · %d/%d checked", counts.Observed, counts.Expected)
	}
	rows := m.tableWindow(title, caption, "STATUS       CHECK",
		"No completed results available", len(r.Checks), func(i int) string {
			c := r.Checks[i]
			style := muted
			switch c.Status {
			case scan.Info, scan.Pass:
				style = accent
			case scan.Warning:
				style = warn
			case scan.Error, scan.Timeout:
				style = bad
			}
			name := display.Clean(c.Name)
			row := style.Render(pad(string(c.Status), 11)) + " " + name
			if !wide && m.layout().width >= 82 {
				row += "  " + muted.Render(display.Clean(c.Summary))
			}
			return row
		})
	if !wide {
		return rows
	}
	c := r.Checks[min(m.cursor, len(r.Checks)-1)]
	width := m.layout().width
	left := width * 53 / 100
	right := width - left - len(textGap)
	preview := []string{section(display.Clean(c.Name), ""), display.Clean(c.Summary), muted.Render(display.Clean(c.Description))}
	if c.Error != "" {
		preview = append(preview, warn.Render(display.Clean(c.Error)))
	}
	if len(c.Evidence) > 0 {
		preview = append(preview, display.Clean(c.Evidence[0].Source)+" · "+display.Clean(c.Evidence[0].Value))
	}
	if c.Recommendation != "" {
		preview = append(preview, display.Clean(c.Recommendation))
	}
	var wrapped []string
	for _, line := range preview {
		wrapped = append(wrapped, strings.Split(ansi.Hardwrap(line, right, true), "\n")...)
	}
	return joinColumns(rows, wrapped[:min(len(wrapped), m.pageHeight())], left)
}

func checkCoverageRows(r scan.Record, checkID string) []string {
	if r.Extended == nil {
		return nil
	}
	rows := windowsIntelligenceRows(r.Extended.Windows, checkID)
	for _, o := range r.Extended.Observations {
		if o.CheckID != checkID {
			continue
		}
		line := o.Field.ID + " · " + o.Scope + " · " + string(o.State)
		if o.Reason != "" {
			line += " · " + strings.ReplaceAll(string(o.Reason), "_", " ")
		}
		if o.Provider != "" {
			line += " · " + o.Provider
		}
		if o.Native != nil {
			line += fmt.Sprintf(" · %s 0x%08x", o.Native.Domain, o.Native.Code)
		}
		rows = append(rows, line)
	}
	if len(rows) == 0 && r.Extended.Issue != "" {
		rows = append(rows, "Coverage "+strings.ReplaceAll(string(r.Extended.Issue), "_", " "))
	}
	return rows
}

func findingStyle(severity string) lipgloss.Style {
	switch severity {
	case "critical", "high":
		return bad
	case "medium":
		return warn
	default:
		return muted
	}
}

type hardwareSection struct {
	title, summary string
	details        []string
	key            string
}

func (m model) latestDiagnostic(check string) *evidence.WindowsIntelligence {
	var latest time.Time
	var result *evidence.WindowsIntelligence
	for _, r := range m.intelligence.records {
		if r.Extended == nil || r.Extended.Windows == nil {
			continue
		}
		for _, source := range r.Extended.Windows.Diagnostics {
			if source.Check == check && source.Observed.After(latest) {
				latest, result = source.Observed, r.Extended.Windows
			}
		}
	}
	return result
}

func (m model) storageDiagnosticRows(mount string) []string {
	report := m.latestDiagnostic("storage.device_health")
	if report == nil {
		return nil
	}
	letter := strings.TrimRight(strings.ToUpper(mount), `\/`)
	for _, source := range report.Diagnostics {
		if source.Check != "storage.device_health" {
			continue
		}
		for _, row := range source.Rows {
			if row.Values["kind"] != "volume" || !slices.Contains(strings.Fields(row.Values["drive_letters"]), letter) {
				continue
			}
			values := []evidence.DiagnosticRow{row}
			diskNumbers := map[string]bool{}
			for _, edge := range source.Rows {
				if edge.Values["volume_guid"] == row.Entity {
					values = append(values, edge)
					diskNumbers[edge.Values["disk_number"]] = true
				}
			}
			for _, disk := range source.Rows {
				if disk.Values["kind"] == "disk" && diskNumbers[disk.Values["disk_number"]] {
					values = append(values, disk)
				}
			}
			source.Rows = values
			return windowsIntelligenceRows(&evidence.WindowsIntelligence{Diagnostics: []evidence.DiagnosticDataset{source}}, source.Check)
		}
	}
	return nil
}

func (m model) settingsRows() []string {
	a := m.app
	rows := []string{section("LOCAL SETTINGS", "TOML"), field("Configuration", display.Text(a.Paths.Config))}
	if a.Settings.Scans == nil {
		return rows
	}
	rows = append(rows, field("Refresh", fmt.Sprintf("%ds", a.Settings.General.RefreshInterval)),
		field("Layout", a.Settings.Interface.Layout+" · "+a.Settings.Interface.Density),
		field("Graphs", a.Settings.Interface.Graphs.GlyphMode),
		field("Default profile", a.Settings.Scans.DefaultProfile),
		field("Scan concurrency", fmt.Sprint(a.Settings.Scans.Concurrency)),
		field("Observation window", m.intelligence.duration.String()),
		field("Scan history", fmt.Sprintf("%d records", a.Settings.Scans.HistoryLimit)),
		field("Report format", a.Settings.Reports.Format),
		field("Report redaction", fmt.Sprint(a.Settings.Reports.Redact)))
	return rows
}

func (m model) intelligenceHints(arrows, vertical string) []binding {
	s := m.intelligence
	tabs := binding{arrows, "Tabs"}
	speed := binding{"+/−", "Duration"}
	scroll := binding{vertical, "Select"}
	switch m.tab {
	case diagnostics:
		if s.legacyChecks || m.capabilityMode {
			return []binding{tabs, {"Enter", "Details"}, {"c", "Capabilities / checks"}, {"d", "Profiles"}, {"r", "Refresh"}}
		}
		if s.feed != nil {
			return []binding{{"Ctrl+C", "Cancel"}, tabs}
		}
		if s.picking {
			return []binding{{"Enter", "Toggle"}, {"r", "Review scope"}, {"Esc", "Profiles"}, scroll}
		}
		if s.results {
			return []binding{{"Enter", "Details"}, {"Esc", "Profiles"}, {"e", "Export"}, {"r", "Repeat"}, tabs}
		}
		return []binding{{"Enter", "Scan"}, tabs, scroll, speed, {"d", "Doctor"}, {"?", "Help"}}
	case securityTab:
		if s.feed != nil && s.progress.Profile == scan.Security {
			return []binding{{"Ctrl+C", "Cancel"}, tabs}
		}
		return []binding{{"r", "Review"}, {"p", "Posture"}, {"s/c/g", "Filters"}, {"/", "Search"}, {"Enter", "Details"}, {"m", "Mark"}, tabs}
	case networkTab, startupTab:
		if s.feed != nil && (s.progress.Profile == scan.Startup && m.tab == startupTab || s.progress.Profile == scan.Network && m.tab == networkTab) {
			return []binding{{"Ctrl+C", "Cancel"}, tabs}
		}
		return []binding{{"r", "Collect"}, {"Enter", "Details"}, {"e", "Export"}, tabs}
	case hardwareTab, providersTab:
		return []binding{{"Enter", "Details"}, {"r", "Refresh"}, tabs, scroll}
	case reportsTab:
		return []binding{{"Enter", "Open"}, {"e", "Export"}, {"f", "Format"}, {"v", "Compare"}, tabs}
	case analysisTab:
		if m.analysisBusy() {
			return []binding{{"Ctrl+C", "Cancel"}, tabs, {"?", "Help"}}
		}
		return []binding{{"r", "Analyze"}, {"Enter", "Details"}, {"l", "Learn"}, {"b", "Baselines"}, {"c", "Coverage"}, {"s", "Software"}, {"Tab", "Modules"}, {"?", "Help"}}
	case settingsTab:
		return []binding{tabs, {"?", "Help"}}
	default:
		return nil
	}
}

func windowsIntelligenceRows(v *evidence.WindowsIntelligence, checkID string) []string {
	if v == nil {
		return nil
	}
	var rows []string
	for _, data := range v.Diagnostics {
		if data.Check != checkID {
			continue
		}
		state := "complete"
		if !data.Complete {
			state = strings.ReplaceAll(string(data.Reason), "_", " ")
		}
		rows = append(rows, fmt.Sprintf("%s · %s · %s · %d observations · %s",
			data.Provider, display.Clean(data.Scope), data.Observed.Local().Format("Jan 02 15:04:05"), len(data.Rows), state))
		for _, row := range data.Rows[:min(10, len(data.Rows))] {
			var labels []string
			for key, value := range row.Values {
				labels = append(labels, key+"="+display.Clean(value))
			}
			for key, reason := range row.Missing {
				labels = append(labels, key+"=["+string(reason)+"]")
			}
			slices.Sort(labels)
			if row.Reason.Valid() {
				labels = append(labels, string(row.Reason))
			}
			rows = append(rows, display.Clean(row.Entity)+" · "+strings.Join(labels, " · "))
		}
		if len(data.Rows) > 10 {
			rows = append(rows, fmt.Sprintf("%d more observations in the evidence report", len(data.Rows)-10))
		}
	}
	switch checkID {
	case "system.events":
		if v.Events == nil {
			return nil
		}
		b := v.Events
		rows = append(rows, fmt.Sprintf("Event Log · %s · %s to %s UTC",
			b.Window.Profile, b.Window.Start.Format("Jan 02 15:04"), b.Window.End.Format("Jan 02 15:04")))
		for _, c := range b.Channels {
			state := "complete"
			if c.Reason.Valid() {
				state = strings.ReplaceAll(string(c.Reason), "_", " ")
			}
			if c.Truncated {
				state = "truncated"
			}
			rows = append(rows, fmt.Sprintf("%s · %d/%d events · %s", c.Channel, c.Count, c.Limit, state))
		}
		for _, event := range b.Records[:min(3, len(b.Records))] {
			rows = append(rows, fmt.Sprintf("%s · %s %d · %s", event.Created.Format("15:04:05 UTC"),
				display.Clean(event.Provider), event.ID, shortIdentity(event.Identity)))
		}
		if len(v.Relationships) != 0 {
			for _, link := range v.Relationships[:min(3, len(v.Relationships))] {
				detail := string(link.Reason)
				if link.Process != "" && link.DeltaMS != nil {
					detail = fmt.Sprintf("%s · %+d ms", shortIdentity(link.Process), *link.DeltaMS)
				}
				rows = append(rows, fmt.Sprintf("4688 · %s · %s · %s", shortIdentity(link.Event), link.Status, detail))
			}
		}
	case "processes.resources":
		if v.Processes == nil {
			return nil
		}
		p := v.Processes
		for _, row := range p.Rows {
			if row.Identity == nil {
				continue
			}
			rows = append(rows, fmt.Sprintf("PID %d · %s · created %s",
				row.PID, shortIdentity(row.Identity.ID), row.Identity.Created.Format("2006-01-02 15:04:05 UTC")))
			if len(rows) == 6 {
				break
			}
		}
	case "network.endpoints":
		if v.Network == nil {
			return nil
		}
		counts := map[string]int{}
		for _, endpoint := range v.Network.Rows {
			counts[endpoint.Status]++
		}
		rows = append(rows, fmt.Sprintf("Endpoint owners · %d verified · %d unresolved · %d ambiguous",
			counts[evidence.Linked], counts[evidence.Unresolved], counts[evidence.Ambiguous]))
		for _, row := range v.Network.Rows[:min(6, len(v.Network.Rows))] {
			detail := strings.ReplaceAll(string(row.Reason), "_", " ")
			if row.Process != nil {
				detail = shortIdentity(row.Process.ID)
			}
			rows = append(rows, fmt.Sprintf("Row %d · %s · PID %d · %s · %s",
				row.Row+1, strings.ToUpper(row.Protocol), row.PID, row.Status, detail))
		}
	}
	return rows
}

func shortIdentity(id string) string {
	return id[:min(len(id), 18)]
}
