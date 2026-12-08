// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"nacht/internal/display"
	analysisEngine "nacht/internal/intelligence"
	"nacht/internal/scan"
)

type analysisState struct {
	analysisReport  analysisEngine.Report
	analysisLoading bool
	analysisRunning bool
}

type analysisCompletion = analysisEngine.Report

func (m model) analysisCount() int { return len(m.intelligence.analysisReport.Results) }
func (m model) analysisBusy() bool { return m.intelligence.analysisRunning }

func (m *model) applyAnalysis(message tea.Msg) (bool, tea.Cmd) {
	s := &m.intelligence
	switch msg := message.(type) {
	case scanEvent:
		if !msg.done || msg.analysis == nil {
			return false, nil
		}
		s.feed, s.cancel, s.analysisRunning = nil, nil, false
		if msg.analysis.ScanID != "" {
			s.analysisReport = *msg.analysis
		}
		m.notice, m.noticeError = "Intelligence analysis recorded.", false
		if msg.err != nil {
			m.notice, m.noticeError = msg.err.Error(), true
		}
		if msg.analysis.Canceled && msg.analysis.ScanID != "" {
			m.notice, m.noticeError = "Analysis interrupted. Completed observations are available.", false
		}
		return true, nil
	case analysisHistoryMsg:
		s.analysisLoading = false
		if !s.analysisRunning && msg.report.ScanID != "" &&
			(s.analysisReport.ScanID == "" || !msg.report.Window.End.Before(s.analysisReport.Window.End)) {
			s.analysisReport = msg.report
		}
		if msg.err != nil && m.tab == analysisTab {
			m.notice, m.noticeError = msg.err.Error(), true
		}
		return true, nil
	default:
		return false, nil
	}
}

type analysisHistoryMsg struct {
	report analysisEngine.Report
	err    error
}

func (m *model) loadAnalysis() tea.Cmd {
	s := &m.intelligence
	if s.analysisLoading || s.analysisRunning {
		return nil
	}
	s.analysisLoading = true
	store := analysisEngine.Store{State: m.app.Paths.State}
	return func() tea.Msg {
		r, err := store.Latest(true)
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		return analysisHistoryMsg{r, err}
	}
}

func (m *model) startAnalysis(learn bool) tea.Cmd {
	s := &m.intelligence
	if s.feed != nil {
		m.notice, m.noticeError = "A scan is already running", true
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	feed := make(chan scanEvent, 16)
	duration, application, parent := s.duration, m.app, m.ctx
	m.cursor, m.offset, m.notice = 0, 0, ""
	s.feed, s.cancel, s.started = feed, cancel, time.Now()
	s.progress = scan.Progress{Profile: scan.Custom, Phase: "QUEUED"}
	s.analysisRunning = true
	run := func() tea.Msg {
		defer cancel()
		r, err := application.Analyze(ctx, duration, learn, func(p scan.Progress) {
			select {
			case feed <- scanEvent{progress: p}:
			default:
			}
		})
		select {
		case feed <- scanEvent{analysis: &r, err: err, done: true}:
		case <-parent.Done():
		}
		return nil
	}
	return tea.Batch(run, m.awaitScan())
}

func (m *model) analysisKey(key string) (bool, tea.Cmd) {
	r := m.intelligence.analysisReport
	switch key {
	case "r", "l":
		return true, m.startAnalysis(key == "l")
	case "enter":
		if len(r.Results) > 0 {
			x := r.Results[min(m.cursor, len(r.Results)-1)]
			m.detailTitle, m.detail, m.offset = x.Title, analysisEngine.Detail(x, analysisEngine.Index(r.Evidence)), 0
		}
		return true, nil
	case "b":
		m.detailTitle, m.offset = "BASELINE LEARNING", 0
		m.detail = []string{"Press l to learn from an eligible observation window. Training needs eight windows per metric and regime."}
		for _, b := range r.Baselines {
			m.detail = append(m.detail, fmt.Sprintf("%s · %s · %d windows", b.Field, b.State, b.Samples), b.Detail)
			if b.Entity.Kind != "system" {
				m.detail = append(m.detail, b.Entity.ID)
			}
		}
		return true, nil
	case "c":
		m.detailTitle, m.detail, m.offset = "EVIDENCE COVERAGE", analysisEngine.Overview(r), 0
		if r.ScanID == "" {
			m.detail = []string{"Run an analysis to inspect evidence coverage."}
			return true, nil
		}
		var reasons []string
		for reason, count := range r.Coverage.Reasons {
			reasons = append(reasons, fmt.Sprintf("%s · %d", reason, count))
		}
		slices.Sort(reasons)
		for _, c := range r.Conflicts {
			reasons = append(reasons, fmt.Sprintf("Conflicting %s · %s · %s", c.Field, c.First, c.Second))
		}
		m.detail = append(m.detail, reasons...)
		m.detail = append(m.detail, r.Notes...)
		return true, nil
	case "s":
		m.detailTitle, m.offset = "SOFTWARE REPUTATION", 0
		m.detail = nil
		for _, rep := range r.Reputation {
			m.detail = append(m.detail, analysisEngine.ExecutableDetails(rep)...)
			m.detail = append(m.detail, "")
		}
		if len(m.detail) == 0 {
			m.detail = []string{"Run an analysis to inspect executable signatures and package declarations."}
		}
		return true, nil
	}
	return false, nil
}

func (m model) analysisRows() []string {
	s := m.intelligence
	if s.analysisRunning {
		p := s.progress
		return []string{section("INTELLIGENCE", "Collecting evidence"), accent.Render(fmt.Sprintf("%d/%d checks · %s", p.Completed, p.Total, time.Since(s.started).Round(time.Second))),
			muted.Render(display.Clean(p.CheckID + " " + p.Phase))}
	}
	r := s.analysisReport
	if r.ScanID == "" {
		hint := "Press r to analyze or l to analyze and learn."
		if s.analysisLoading {
			hint = "Reading intelligence history…"
		}
		return []string{section("INTELLIGENCE", ""), muted.Render(hint)}
	}
	var findings, warnings, observations, insufficient int
	for _, result := range r.Results {
		switch result.Status {
		case "FINDING":
			findings++
		case "WARNING":
			warnings++
		case "ABSTAIN":
			insufficient++
		default:
			observations++
		}
	}
	health := accent
	if warnings > 0 || findings > 0 || strings.Contains(strings.ToLower(r.Health), "review") {
		health = warn
	} else if r.ScanStatus != "COMPLETED" {
		health = muted
	}
	counts := fmt.Sprintf("Findings %d   Warnings %d   Observations %d   Insufficient %d", findings, warnings, observations, insufficient)
	latest := "Latest analysis"
	if !r.Window.End.IsZero() {
		latest += " · " + r.Window.End.Local().Format("02 Jan 2006 15:04")
	}
	if r.ScanStatus != "" {
		latest += " · " + r.ScanStatus
	}
	learning := map[string]string{
		"analysis_only": "Analysis only", "saved": "Learning saved", "eligible": "Learning requested",
		"partial": "Learning partially saved", "interrupted": "Learning interrupted",
	}[r.Learning]
	if learning == "" {
		learning = "No learning recorded"
	}
	warming := 0
	for _, baseline := range r.Baselines {
		if baseline.State == "insufficient_history" {
			warming++
		}
	}
	baseline := fmt.Sprintf("Baseline · %s · %d metrics · %d warming up", learning, len(r.Baselines), warming)
	rows := []string{section("INTELLIGENCE", ""), health.Render(display.Clean(r.Health))}
	rows = append(rows, m.wrap([]string{counts, muted.Render(latest), muted.Render(baseline)})...)
	if len(r.Results) == 0 {
		return append(rows, "", muted.Render("No results in the latest analysis."))
	}
	height := m.pageHeight()
	if height >= len(rows)+5 {
		rows = append(rows, "", "  "+muted.Render("STATUS        DIAGNOSTIC RESULT"))
	}
	rows = rows[:min(len(rows), max(0, height-1))]
	available := height - len(rows)
	footer := available > 1 && len(r.Results) >= available
	if footer {
		available--
	}
	selected, first, last := m.selectionRows(available, len(r.Results), func(i int) string {
		x := r.Results[i]
		style, status := muted, x.Status
		switch x.Status {
		case "WARNING":
			style = warn
		case "FINDING":
			style = bad
		case "ABSTAIN":
			status = "Insufficient"
		case "CANDIDATE":
			style, status = accent, "Candidate"
		case "OBSERVATION":
			status = "Observation"
		}
		return style.Render(pad(status, 12)) + " " + display.Clean(x.Title)
	})
	rows = append(rows, selected...)
	if footer {
		rows = append(rows, muted.Render(fmt.Sprintf("  %d–%d of %d", first+1, last, len(r.Results))))
	}
	return rows
}
