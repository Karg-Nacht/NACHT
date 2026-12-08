// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"nacht/internal/display"
	"nacht/internal/telemetry"
)

func (m model) dashboard(f frame) dashboardView {
	var v dashboardView
	if m.snapshot.CollectedAt.IsZero() {
		v.rows = []string{section("System overview", ""), muted.Render("Waiting for the first system sample")}
		return v
	}

	band, panel := painter(bandStyle), painter(panelStyle)
	render := func(id panelID, title, caption string, width int, rows []string) []string {
		prefix, style := "  ", panelTitle
		if m.panel == id {
			prefix, style = m.glyph("›", ">")+" ", focus
		}
		title = style.Render(prefix + title)
		if caption != "" && ansi.StringWidth(title)+ansi.StringWidth(caption)+3 <= width {
			title = alignEnds(title, muted.Render(caption)+" ", width)
		}
		result := make([]string, 1, len(rows)+1)
		result[0] = band.row(title, width)
		for _, row := range rows {
			result = append(result, panel.row(strings.Repeat(" ", panelInset)+clip(row, innerWidth(width)), width))
		}
		return result
	}

	widths := columnWidths(f.width, f.columns)
	cpu := func(w int) []string { return render(cpuPanel, "CPU", "", w, m.cpuRows(innerWidth(w), f.secondary)) }
	ram := func(w int) []string {
		return render(memoryPanel, "Memory", "", w, m.memoryRows(innerWidth(w), f.secondary))
	}
	gpu := func(w int) []string {
		return render(gpuPanel, "GPU", m.gpuCaption(), w, m.gpuRows(innerWidth(w), f.secondary))
	}
	disk := func(w int) []string {
		return render(storagePanel, "Storage", m.storageCaption(), w, m.dashboardVolumes(innerWidth(w), f.mode != compactLayout))
	}
	switch f.columns {
	case 1:
		v.add(f.gap, cpu(f.width), cpuPanel)
		v.add(f.gap, ram(f.width), memoryPanel)
		v.add(f.gap, gpu(f.width), gpuPanel)
		v.add(f.gap, disk(f.width), storagePanel)
	case 2:
		v.addRow(f.gap, widths, []panelID{cpuPanel, memoryPanel}, cpu(widths[0]), ram(widths[1]))
		v.addRow(f.gap, widths, []panelID{gpuPanel, storagePanel}, gpu(widths[0]), disk(widths[1]))
	default:
		v.addRow(f.gap, widths, []panelID{cpuPanel, memoryPanel, gpuPanel}, cpu(widths[0]), ram(widths[1]), gpu(widths[2]))
		supplement := m.dashboardSupplement()
		widths = columnWidths(f.width, 1+len(supplement))
		rows := [][]string{disk(widths[0])}
		for i, card := range supplement {
			w := widths[i+1]
			rows = append(rows, render(panelCount, card.title, "", w, card.rows(innerWidth(w))))
		}
		v.addRow(f.gap, widths, []panelID{storagePanel}, rows...)
	}
	width := innerWidth(f.width)
	host := render(hostPanel, "Host", "", f.width, m.hostRows(width, f.secondary))
	if m.graphsVisible() {
		available := f.body - len(v.rows) - len(host) - 2*f.gap - 1
		activity := m.activityCharts(width, available)
		caption := fmt.Sprintf("Last %ds · newest at right", m.historyWindow()/time.Second)
		v.add(f.gap, render(activityPanel, "Activity history", caption, f.width, activity), activityPanel)
	}
	v.add(f.gap, host, hostPanel)
	return v
}

func innerWidth(width int) int { return max(1, width-2*panelInset) }

func (m model) graphsVisible() bool {
	options := m.app.Settings.Interface
	return options.ShowGraphs && !options.CompactMode
}

func (m model) secondaryMetrics() bool { return m.app.Settings.Interface.ShowSecondaryMetrics }

func (m model) loadMeter(label string, value telemetry.Number, width int) string {
	formatted := number(value)
	if !measured(value).valid {
		return secondaryText.Render(label) + textGap + muted.Render(formatted)
	}
	left := secondaryText.Render(label) + textGap + metricText.Render(padLeft(formatted, 6))
	cells := min(28, width-ansi.StringWidth(left)-len(textGap))
	if cells < 4 {
		return left
	}
	utilization := max(0, min(100, *value.Value))
	used := int(math.Round(utilization * float64(cells) / 100))
	return left + textGap + accent.Render(strings.Repeat(m.glyph("━", "#"), used)) +
		meterTrack.Render(strings.Repeat(m.glyph("─", "-"), cells-used))
}

func field(label, value string) string {
	return secondaryText.Render(label+" ") + value
}

func metricField(label string, n telemetry.Number) string {
	if !measured(n).valid {
		return ""
	}
	return field(label, display.Number(n))
}

func (m model) cpuRows(width int, expanded bool) []string {
	c := m.snapshot.CPU
	rows := []string{m.loadMeter("Load", c.Usage, width)}
	if c.Model != "" {
		rows = append(rows, display.Text(c.Model))
	}
	clock := metricField("Clock", c.Current)
	if clock == "" {
		clock = metricField("Max clock", c.Max)
	}
	if !m.secondaryMetrics() {
		return append(rows, wrapFields(width, clock)...)
	}
	cores := ""
	if c.Physical > 0 && c.Logical > 0 {
		cores = field("Cores/threads", fmt.Sprintf("%d/%d", c.Physical, c.Logical))
	} else if c.Physical > 0 {
		cores = field("Cores", fmt.Sprint(c.Physical))
	} else if c.Logical > 0 {
		cores = field("Threads", fmt.Sprint(c.Logical))
	}
	temp := metricField("Temp", telemetry.CPUTemperature(m.snapshot.Sensors))
	rows = append(rows, wrapFields(width, clock, cores, temp)...)
	if expanded {
		rows = append(rows, wrapFields(width, metricField("Power", c.Power))...)
	}
	return rows
}

func (m model) memoryRows(width int, expanded bool) []string {
	r := m.snapshot.Memory
	used, free, total := display.Bytes(r.Used), display.Bytes(r.Available), display.Bytes(r.Total)
	rows := []string{m.loadMeter("Used", r.Usage, width)}
	if r.Used.Value == nil && r.Available.Value == nil && r.Total.Value == nil {
		return rows
	}
	rows = append(rows, wrapFields(width, field("Used", used), field("Available", free), field("Total", total))...)
	if expanded && m.secondaryMetrics() && r.Cached.Value != nil {
		rows = append(rows, field("Cached", display.Bytes(r.Cached)))
	}
	return rows
}

func gpuKey(g telemetry.GPU) string {
	if g.ID != "" {
		return g.ID
	}
	return g.Manufacturer + "/" + g.Model
}

func (m model) primaryGPU() *telemetry.GPU {
	gpus := m.snapshot.GPUs
	for i := range gpus {
		if gpuKey(gpus[i]) == m.gpuID {
			return &gpus[i]
		}
	}
	if len(gpus) > 0 {
		return &gpus[0]
	}
	return nil
}

func (m model) gpuCaption() string {
	if n := len(m.snapshot.GPUs); n > 1 {
		return fmt.Sprintf("%d adapters", n)
	}
	return ""
}

func (m model) gpuRows(width int, expanded bool) []string {
	g := m.primaryGPU()
	if g == nil {
		return []string{m.collectorState("gpu", "GPU telemetry unavailable")}
	}
	rows := []string{m.loadMeter("Load", g.Usage, width), display.Text(g.Model)}
	vram := ""
	if g.VRAMUsed.Value != nil || g.VRAMTotal.Value != nil {
		vram = field("VRAM", display.Bytes(g.VRAMUsed)+" / "+display.Bytes(g.VRAMTotal))
	}
	metrics := []string{vram, metricField("Temp", g.Temperature)}
	if m.secondaryMetrics() {
		metrics = append(metrics, metricField("Power", g.Power), metricField("Core", g.CoreClock))
	}
	rows = append(rows, wrapFields(width, metrics...)...)
	if expanded && m.secondaryMetrics() {
		rows = append(rows, wrapFields(width, metricField("Memory clock", g.MemoryClock), metricField("Fan", g.Fan))...)
	}
	return rows
}

func (m model) collectorState(id, fallback string) string {
	if m.snapshot.Issues[id] == telemetry.ErrDisabled.Error() {
		return muted.Render("Disabled")
	}
	return muted.Render(fallback)
}

func (m model) storageCaption() string {
	if n := len(m.snapshot.Volumes); n == 1 {
		return "1 volume"
	} else if n > 1 {
		return fmt.Sprintf("%d volumes", n)
	}
	return ""
}

func (m model) lowDisk(v telemetry.Volume) bool {
	return v.Total.Value != nil && v.Available.Value != nil && *v.Total.Value != 0 &&
		100*float64(*v.Available.Value)/float64(*v.Total.Value) < m.app.Settings.Diagnostics.LowDiskWarningPercent
}

func (m model) dashboardVolumes(width int, roomy bool) []string {
	volumes := m.volumes()
	if len(volumes) == 0 {
		message := "No mounted volumes"
		if m.snapshot.Issues["storage"] != "" {
			message = "Storage telemetry unavailable"
		}
		return []string{m.collectorState("storage", message)}
	}
	const capacityWidth, usageWidth = 10, 7
	mountWidth := width - capacityWidth - usageWidth - 2
	withTotal := roomy && mountWidth >= 22
	if withTotal {
		mountWidth -= capacityWidth + 1
	}
	stacked := mountWidth < 7
	format := func(mount, usage, available, total string) string {
		mount = ansi.Truncate(mount, mountWidth, m.glyph("…", "~"))
		row := pad(mount, mountWidth) + " " + padLeft(usage, usageWidth) + " " + padLeft(available, capacityWidth)
		if withTotal {
			row += " " + padLeft(total, capacityWidth)
		}
		return row
	}
	rows := make([]string, 0, len(volumes)+1)
	if !stacked {
		rows = append(rows, muted.Render(format("Mount", "Used", "Free", "Total")))
	}
	for _, v := range volumes {
		usage := metricText.Render(number(v.Usage))
		if m.lowDisk(v) {
			usage = warn.Render(number(v.Usage))
		}
		mount := v.Mount
		if mount == "" {
			mount = v.Device
		}
		free := display.Bytes(v.Available)
		if stacked {
			rows = append(rows, ansi.Truncate(display.Text(mount), width, m.glyph("…", "~")),
				alignEnds(usage, free, width))
		} else {
			rows = append(rows, format(display.Text(mount), usage, free, display.Bytes(v.Total)))
		}
	}
	return rows
}

func (m model) hostRows(width int, expanded bool) []string {
	h := m.snapshot.Host
	if h.Hostname == "" && h.OS == "" && h.Kernel == "" && h.Boot.IsZero() && h.Processes == 0 {
		return []string{muted.Render("Host telemetry unavailable")}
	}
	identity := display.Text(h.Hostname)
	if h.OS != "" {
		identity += textGap + secondaryText.Render(display.Clean(strings.TrimSpace(h.OS+" "+h.Version)))
	}
	uptime, processes := "", ""
	if !h.Boot.IsZero() || h.Uptime > 0 {
		uptime = field("Uptime", (time.Duration(h.Uptime) * time.Second).String())
	}
	if h.Processes > 0 {
		processes = field("Processes", fmtCount(h.Processes))
	}
	rows := wrapFields(width, identity, uptime, processes)
	if expanded && m.secondaryMetrics() {
		arch, kernel := "", ""
		if h.Architecture != "" {
			arch = field("Arch", display.Text(h.Architecture))
		}
		if h.Kernel != "" {
			kernel = field("Kernel", display.Text(h.Kernel))
		}
		rows = append(rows, wrapFields(width, arch, kernel)...)
	}
	return rows
}

func fmtCount(n uint64) string {
	if n == 0 {
		return display.NA
	}
	return fmt.Sprint(n)
}

func (v *dashboardView) addRow(gap int, widths []int, ids []panelID, cards ...[]string) {
	rows := cards[0]
	width := widths[0]
	for i := 1; i < len(cards); i++ {
		rows = joinColumns(rows, cards[i], width)
		width += columnGap + widths[i]
	}
	v.add(gap, rows, ids...)
	for i, id := range ids {
		v.positions[id].end = v.positions[id].start + len(cards[i])
	}
}

func (m model) activityCharts(width, height int) []string {
	var rows []string
	for _, band := range m.activityBands(width, height, m.graphs()) {
		chart := m.graphChart(band.series[0], band.widths[0], band.levels)
		if len(band.series) == 2 {
			right := m.graphChart(band.series[1], band.widths[1], band.levels)
			chart = joinColumns(chart, right, band.widths[0])
		}
		rows = append(rows, chart...)
	}
	return rows
}
