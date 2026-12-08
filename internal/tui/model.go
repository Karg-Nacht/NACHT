// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"nacht/internal/app"
	"nacht/internal/control"
	"nacht/internal/core"
	"nacht/internal/processes"
	"nacht/internal/telemetry"
)

const (
	system = iota
	processTable
	storage
	diagnostics
	services
	securityTab
	networkTab
	startupTab
	hardwareTab
	providersTab
	reportsTab
	settingsTab
	analysisTab
	tabCount
)

type model struct {
	ctx context.Context
	app *app.App

	width, height           int
	tab, cursor             int
	trackSelection          bool
	panel                   panelID
	offset, dashboardOffset int
	dashboardManual         bool
	unicode                 bool
	gpuID                   string
	lastSuccessful          time.Time
	sort                    processes.Sort
	runningOnly             bool
	byUsage                 bool
	searching               bool
	query                   textinput.Model
	snapshot                telemetry.Snapshot
	history                 *historyBuffer
	processes               []processes.Entry
	resourceLeaders         [2][]processes.Entry
	services                []control.Service
	checks                  []app.Check
	capabilities            []core.Assessment
	capabilityMode          bool
	discovering             bool
	capabilitiesAt          time.Time
	collecting              bool
	loading                 [tabCount]bool
	loaded                  [tabCount]time.Time
	issues                  [tabCount]string
	intelligence            intelligence
	hardware                hardwareView
	detail                  []string
	detailTitle             string
	detailProcess           *processes.Entry
	detailService           *control.Service
	inspectID               uint64
	plan                    *control.Plan
	preparing               bool
	executing               bool
	help                    bool
	notice                  string
	noticeError             bool
	configWarning           string
}

type tick struct{}
type snapshotMsg telemetry.Snapshot
type processMsg struct {
	items []processes.Entry
	err   error
}
type serviceMsg struct {
	items []control.Service
	err   error
}
type checksMsg []app.Check
type capabilitiesMsg []core.Assessment
type detailMsg struct {
	id      uint64
	process *processes.Detail
	service *control.Service
	err     error
}
type planMsg struct {
	plan control.Plan
	err  error
}
type outcomeMsg struct {
	plan control.Plan
	err  error
}

func Run(ctx context.Context, a *app.App, configWarning string) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.RunMonitoring(ctx)
	}()
	defer func() { cancel(); <-done }()
	m := newModel(ctx, a, configWarning)
	m.unicode = terminalUnicode(a.Settings.General.UseUnicode)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx))
	_, err := p.Run()
	if errors.Is(err, tea.ErrProgramKilled) && ctx.Err() != nil {
		return nil
	}
	return err
}

func newModel(ctx context.Context, a *app.App, warning string) model {
	input := textinput.New()
	input.Prompt, input.Placeholder, input.CharLimit = "/ ", "Process name", 128
	input.Width = 48
	input.PromptStyle, input.PlaceholderStyle, input.TextStyle = shortcut, muted, secondaryText
	m := model{ctx: ctx, app: a, width: 80, height: 24, sort: processes.ByCPU, byUsage: true,
		query: input, collecting: true, discovering: true, configWarning: warning, unicode: a.Settings.General.UseUnicode, history: &historyBuffer{}}
	if control.ReadOnly {
		m.intelligence = newIntelligence(a)
		m.hardware.loading[0] = true
	}
	return m
}

func (m model) Init() tea.Cmd {
	var hardware tea.Cmd
	if control.ReadOnly {
		hardware = m.fetchHardware(0)
	}
	return tea.Batch(m.nextTick(), m.collect(), m.discover(false), m.loadHistory(false), hardware)
}

func (m model) nextTick() tea.Cmd {
	return tea.Tick(time.Duration(m.app.Settings.General.RefreshInterval)*time.Second, func(time.Time) tea.Msg { return tick{} })
}

func (m model) collect() tea.Cmd {
	return func() tea.Msg { return snapshotMsg(m.app.Monitor(m.ctx)) }
}

func (m model) discover(force bool) tea.Cmd {
	return func() tea.Msg { return capabilitiesMsg(m.app.Discover(m.ctx, force)) }
}

func (m *model) refresh(force bool) tea.Cmd {
	var cmds []tea.Cmd
	if !m.collecting {
		m.collecting = true
		cmds = append(cmds, m.collect())
	}
	return tea.Batch(append(cmds, m.refreshTab(force))...)
}

func (m *model) refreshTab(force bool) tea.Cmd {
	tab := m.tab
	if control.ReadOnly && tab == hardwareTab {
		return m.refreshHardware(force)
	}
	if control.ReadOnly && (tab > services || tab == diagnostics && !m.intelligence.legacyChecks) {
		return nil
	}
	gap := time.Duration(m.app.Settings.General.RefreshInterval) * time.Second
	if tab == system && m.layout().mode == expandedLayout {
		tab = processTable
		gap = max(5*time.Second, gap)
	}
	if tab == diagnostics || tab == services {
		gap = max(8*time.Second, gap)
	}
	if tab == system || tab == storage || m.loading[tab] || (!force && time.Since(m.loaded[tab]) < gap) {
		return nil
	}
	if tab == diagnostics && m.capabilityMode {
		return nil
	}
	if tab == diagnostics && m.snapshot.CollectedAt.IsZero() {
		return nil
	}
	m.loading[tab] = true
	ctx, a, snapshot := m.ctx, m.app, m.snapshot
	switch tab {
	case processTable:
		return func() tea.Msg { items, err := a.Processes(ctx, false); return processMsg{items, err} }
	case services:
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(ctx, app.CollectionTimeout)
			defer cancel()
			items, err := a.Services(ctx)
			return serviceMsg{items, err}
		}
	default:
		return func() tea.Msg { return checksMsg(a.Checks(ctx, snapshot)) }
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if control.ReadOnly {
		if handled, cmd := m.applyIntelligence(msg); handled {
			return m, cmd
		}
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		previous := m
		m.width, m.height = max(1, msg.Width), max(1, msg.Height)
		f := m.layout()
		m.query.Width = max(1, min(f.width-4, 48))
		if m.tab == analysisTab && (m.help || m.detailTitle != "") {
			m.offset = scrollOffset(m.offset, len(m.detailLines()), f.body)
		}
		if m.tab == system {
			m.resizeDashboard(previous, f)
			if f.mode == expandedLayout {
				return m, m.refreshTab(false)
			}
		}
	case hardwareMsg:
		m.acceptHardware(msg)
	case tick:
		cmd := m.refresh(false)
		return m, tea.Batch(m.nextTick(), cmd)
	case capabilitiesMsg:
		m.discovering = false
		m.capabilitiesAt = time.Now()
		m.capabilities = msg
		if m.tab == diagnostics && m.capabilityMode {
			m.cursor = min(m.cursor, max(0, len(m.capabilities)-1))
		}
	case snapshotMsg:

		m.collecting = false
		m.snapshot = telemetry.Snapshot(msg)
		gpu := m.primaryGPU()
		if gpu != nil {
			m.gpuID = gpuKey(*gpu)
		}
		m.history.record(m.snapshot, gpu)
		if status := snapshotHealth(m.snapshot); status == operational || status == partial {
			m.lastSuccessful = m.snapshot.CollectedAt
		}
		if m.panel != cpuPanel {
			m.revealDashboardFocus()
		}
		cmd := m.refreshTab(false)
		if !m.discovering && time.Since(m.capabilitiesAt) >= 8*time.Second {
			m.discovering = true
			a := m.app
			return m, tea.Batch(cmd, func() tea.Msg { return capabilitiesMsg(a.Registry().Capabilities()) })
		}
		return m, cmd
	case processMsg:
		var selected processes.Entry
		if m.trackSelection && m.tab == processTable {
			if items := m.visibleProcesses(); m.cursor < len(items) {
				selected = items[m.cursor]
			}
		}
		if msg.items != nil {
			m.processes = msg.items
			m.resourceLeaders[0] = topResources(msg.items, processes.ByCPU)
			m.resourceLeaders[1] = topResources(msg.items, processes.ByMemory)
		}
		if msg.err != nil {
			m.resourceLeaders = [2][]processes.Entry{}
		}
		m.finishLoad(processTable, msg.err)
		if m.tab == processTable {
			items := m.visibleProcesses()
			m.cursor = min(m.cursor, max(0, len(items)-1))
			if m.trackSelection {
				for i, item := range items {
					if item.PID == selected.PID && sameStart(item, selected) {
						m.cursor = i
						break
					}
				}
			}
		}
	case serviceMsg:
		selected := ""
		if m.cursor < len(m.services) {
			selected = m.services[m.cursor].Name
		}
		if msg.items != nil {
			m.services = msg.items
		}
		m.finishLoad(services, msg.err)
		if m.tab == services {
			m.cursor = min(m.cursor, max(0, len(m.services)-1))
			for i, item := range m.services {
				if item.Name == selected {
					m.cursor = i
					break
				}
			}
		}
	case checksMsg:
		m.checks = msg
		m.finishLoad(diagnostics, nil)
	case detailMsg:
		if msg.id == m.inspectID && m.detailTitle != "" {
			m.applyDetail(msg)
		}
	case planMsg:
		m.preparing = false
		if msg.err != nil {
			m.notice, m.noticeError = msg.err.Error(), true
		} else {
			m.plan = &msg.plan
			m.offset = 0
		}
	case outcomeMsg:
		m.executing = false
		if msg.err != nil {
			m.notice, m.noticeError = msg.err.Error(), true
		} else {
			m.notice, m.noticeError = fmt.Sprintf("%s · %s submitted successfully", msg.plan.Operation, msg.plan.Target), false
		}
		cmd := m.refresh(true)
		return m, cmd
	case tea.KeyMsg:
		if cmd := m.key(msg); cmd != nil {
			return m, cmd
		}
	}
	return m, nil
}

func (m *model) finishLoad(tab int, err error) {
	m.loading[tab], m.loaded[tab], m.issues[tab] = false, time.Now(), ""
	if err != nil {
		m.issues[tab] = err.Error()
	}
}

func sameStart(a, b processes.Entry) bool {
	if a.Started == nil || b.Started == nil {
		return a.Started == nil && b.Started == nil
	}
	return a.Started.Equal(*b.Started)
}

func (m model) visibleProcesses() []processes.Entry {
	return processes.Filter(m.processes, m.query.Value(), m.sort, m.runningOnly)
}

func (m model) volumes() []telemetry.Volume {
	if m.byUsage {
		return app.SortVolumes(m.snapshot.Volumes)
	}
	return m.snapshot.Volumes
}

func (m *model) key(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	if control.ReadOnly {
		if handled, cmd := m.intelligenceKey(key); handled {
			return cmd
		}
	}
	if key == "ctrl+c" && !m.executing {
		return tea.Quit
	}
	if m.executing || m.preparing {
		return nil
	}
	if !control.ReadOnly && m.plan != nil {
		switch key {
		case "esc", "n":
			m.plan = nil
			m.offset = 0
			m.notice, m.noticeError = "Operation cancelled", false
		case "up", "down":
			step := 1
			if key == "up" {
				step = -1
			}
			m.offset = max(0, min(m.offset+step, len(m.confirmation())-m.pageHeight()))
		case "y":
			plan := *m.plan
			m.plan, m.executing = nil, true
			m.offset = 0
			return func() tea.Msg {
				ctx, cancel := context.WithTimeout(m.ctx, app.OperationTimeout)
				defer cancel()
				return outcomeMsg{plan, m.app.Control.Execute(ctx, plan, true)}
			}
		}
		return nil
	}
	if m.searching {
		if key == "esc" || key == "enter" {
			if key == "esc" {
				m.query.SetValue("")
			}
			m.searching = false
			m.query.Blur()
			return nil
		}
		var cmd tea.Cmd
		m.query, cmd = m.query.Update(msg)
		m.cursor, m.trackSelection = 0, false
		return cmd
	}
	if m.help || m.detailTitle != "" {
		switch key {
		case "esc", "?":
			m.offset = 0
			m.help, m.detailTitle, m.detailProcess, m.detailService = false, "", nil, nil
		case "up":
			m.offset = max(0, m.offset-1)
		case "down":
			m.offset = min(m.offset+1, max(0, len(m.detailLines())-m.pageHeight()))
		case "pgup":
			m.offset = max(0, m.offset-m.pageHeight())
		case "pgdown":
			m.offset = min(m.offset+m.pageHeight(), max(0, len(m.detailLines())-m.pageHeight()))
		default:
			return m.action(key)
		}
		return nil
	}
	switch key {
	case "q", "Q":
		return tea.Quit
	case "?":
		m.help, m.offset = true, 0
	case "right":
		return m.switchTab(1)
	case "left":
		return m.switchTab(-1)
	case "tab", "shift+tab":
		step := 1
		if key == "shift+tab" {
			step = -1
		}
		if m.tab != system {
			return m.switchTab(step)
		}
		m.panel = (m.panel + panelID(step) + panelCount) % panelCount
		if m.panel == activityPanel && !m.graphsVisible() {
			m.panel += panelID(step)
		}
		m.dashboardManual = false
		m.revealDashboardFocus()
	case "c":
		if m.tab == diagnostics {
			m.capabilityMode, m.cursor, m.offset = !m.capabilityMode, 0, 0
			return m.refreshTab(false)
		}
	case "r", "R":
		if m.tab == diagnostics && !m.discovering {
			m.discovering = true
			return tea.Batch(m.refresh(true), m.discover(true))
		}
		m.notice, m.noticeError = "", false
		return m.refresh(true)
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.move(key)
	case "enter":
		return m.inspect()
	case "/":
		if m.tab == processTable {
			m.query.Placeholder = "Process name"
			m.searching = true
			return m.query.Focus()
		}
	case "esc":
		if m.tab == processTable {
			m.query.SetValue("")
			m.cursor, m.trackSelection = 0, false
		}
	case "s":
		if m.tab == processTable {
			order := map[processes.Sort]processes.Sort{processes.ByCPU: processes.ByMemory, processes.ByMemory: processes.ByPID, processes.ByPID: processes.ByCPU}
			m.sort, m.cursor, m.trackSelection = order[m.sort], 0, false
		} else if m.tab == storage {
			m.byUsage, m.cursor = !m.byUsage, 0
		} else {
			return m.action(key)
		}
	case "f":
		if m.tab == processTable {
			m.runningOnly, m.cursor, m.trackSelection = !m.runningOnly, 0, false
		}
	default:
		return m.action(key)
	}
	return nil
}

func (m *model) switchTab(step int) tea.Cmd {
	if control.ReadOnly {
		order := moduleOrder()
		index := 0
		for i, tab := range order {
			if tab == m.tab {
				index = i
				break
			}
		}
		return m.openModule(order[(index+step+len(order))%len(order)])
	}
	m.tab = (m.tab + step + len(app.Modules())) % len(app.Modules())
	m.cursor, m.offset, m.notice = 0, 0, ""
	m.trackSelection = false
	if m.tab == system {
		m.revealDashboardFocus()
	}
	return m.refreshTab(false)
}

func (m *model) revealDashboardFocus() {
	if m.tab == system && !m.dashboardManual && !m.snapshot.CollectedAt.IsZero() {
		f := m.layout()
		m.dashboardOffset = m.dashboard(f).reveal(m.panel, m.dashboardOffset, f.body)
	}
}

func (m *model) move(key string) {
	length := 0
	switch m.tab {
	case system:
		f := m.layout()
		length = max(0, len(m.dashboard(f).rows)-f.body) + 1
		m.dashboardOffset = min(m.dashboardOffset, length-1)
		m.dashboardManual = true
	case processTable:
		length = len(m.visibleProcesses())
	case storage:
		length = len(m.snapshot.Volumes)
	case diagnostics:
		length = len(m.checks)
		if m.capabilityMode {
			length = len(m.capabilities)
		}
	case services:
		length = len(m.services)
	}
	if control.ReadOnly {
		if count, handled := m.intelligenceCount(); handled {
			length = count
		}
	}
	target := &m.cursor
	if m.tab == system {
		target = &m.dashboardOffset
	} else if m.tab == processTable && length > 0 {
		m.trackSelection = true
	}
	step := 1
	if strings.HasPrefix(key, "pg") {
		step = max(1, m.pageHeight()-3)
	}
	switch key {
	case "home":
		*target = 0
	case "end":
		*target = max(0, length-1)
	case "up", "pgup":
		*target = max(0, *target-step)
	default:
		*target = min(max(0, length-1), *target+step)
	}
}

func (m *model) inspect() tea.Cmd {
	m.offset = 0
	switch m.tab {
	case system:
		m.detailTitle, m.detail = m.systemDetail()
	case processTable:
		items := m.visibleProcesses()
		if m.cursor >= len(items) {
			return nil
		}
		entry := items[m.cursor]
		m.detailTitle, m.detail = "PROCESS", []string{"Reading process details…"}
		m.inspectID++
		id := m.inspectID
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(m.ctx, app.CollectionTimeout)
			defer cancel()
			detail, err := processes.Inspect(ctx, entry.PID)
			if err == nil && !sameStart(detail.Entry, entry) && entry.Started != nil {
				err = control.ErrIdentity
			}
			detail.CPU = entry.CPU
			return detailMsg{id: id, process: &detail, err: err}
		}
	case storage:
		volumes := m.volumes()
		if m.cursor < len(volumes) {
			volume := volumes[m.cursor]
			m.detailTitle, m.detail = "VOLUME", append(volumeDetail(volume), m.storageDiagnosticRows(volume.Mount)...)
		}
	case diagnostics:
		if m.capabilityMode {
			m.inspectCapability()
			return nil
		}
		if m.cursor < len(m.checks) {
			check := m.checks[m.cursor]
			m.detailTitle, m.detail = check.Name, []string{check.Status, check.Description, check.Evidence}
			if check.Next != "" {
				m.detail = append(m.detail, "", check.Next)
			}
		}
	case services:
		if m.cursor >= len(m.services) {
			return nil
		}
		name := m.services[m.cursor].Name
		m.detailTitle, m.detail = "SERVICE", []string{"Reading service status…"}
		m.inspectID++
		id := m.inspectID
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(m.ctx, app.CollectionTimeout)
			defer cancel()
			detail, err := m.app.Control.Platform.Service(ctx, name)
			return detailMsg{id: id, service: &detail, err: err}
		}
	}
	return nil
}

func (m *model) action(key string) tea.Cmd {
	if control.ReadOnly {
		return nil
	}
	if m.help {
		return nil
	}
	var request control.Request
	switch m.tab {
	case processTable:
		if key != "x" && key != "X" {
			return nil
		}
		if m.detailProcess != nil {
			request.Process = *m.detailProcess
		} else if entries := m.visibleProcesses(); m.detailTitle == "" && m.cursor < len(entries) {
			request.Process = entries[m.cursor]
		} else {
			return nil
		}
		request.Kind = control.Terminate
		if key == "X" {
			request.Kind = control.Force
		}
	case services:
		kinds := map[string]control.Kind{"s": control.Start, "x": control.Stop, "b": control.Restart}
		request.Kind = kinds[key]
		if request.Kind == "" {
			return nil
		}
		if m.detailService != nil {
			request.Service = m.detailService.Name
		} else if m.detailTitle == "" && m.cursor < len(m.services) {
			request.Service = m.services[m.cursor].Name
		} else {
			return nil
		}
	default:
		return nil
	}
	m.preparing = true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, app.CollectionTimeout)
		defer cancel()
		plan, err := m.app.Control.Preview(ctx, request)
		return planMsg{plan, err}
	}
}

func sortedIssues(issues map[string]string) []string {
	keys := make([]string, 0, len(issues))
	for key := range issues {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
