// SPDX-License-Identifier: GPL-3.0-only

package tui

import "github.com/charmbracelet/x/ansi"

const (
	minViewWidth   = 18
	minViewHeight  = 7
	twoColumnsAt   = 76
	activityPairAt = 70
)

type layoutMode uint8

const (
	compactLayout layoutMode = iota
	standardLayout
	expandedLayout
)

type frame struct {
	width, margin, body int
	columns, gap        int
	mode                layoutMode
	secondary           bool
}

func (m model) layout() frame {
	margin := 0
	switch {
	case m.width >= 160:
		margin = 3
	case m.width >= 104:
		margin = 2
	case m.width >= 56:
		margin = 1
	}
	chrome := 5 // identity, navigation, rule, status, shortcuts
	if m.hasMessage() && m.height >= 10 {
		chrome++
	}
	f := frame{width: m.width - 2*margin, margin: margin, body: max(1, m.height-chrome), columns: 1}
	room := max(1, m.height-6)
	options := m.app.Settings.Interface
	// Explicit modes may enter at their minimum usable dimensions. A mode
	// that does not fit falls back to the next layout.
	if (m.width >= 104 && room >= 27) || (options.Layout == "standard" && f.width >= 86 && room >= 23) {
		f.mode = standardLayout
	}
	if (m.width >= 160 && room >= 37) || (options.Layout == "expanded" && f.width >= 138 && room >= 33) {
		f.mode = expandedLayout
	}
	switch {
	case options.Layout == "compact" || options.CompactMode:
		f.mode = compactLayout
	case options.Layout == "standard":
		f.mode = min(f.mode, standardLayout)
	}
	if m.tab == system && f.width >= twoColumnsAt {
		f.columns = 2
		if f.mode == expandedLayout {
			f.columns = 3
		}
	}
	if f.mode != compactLayout && options.Density != "compact" {
		f.gap, f.secondary = 1, true
	}
	return f
}

func (m model) pageHeight() int { return m.layout().body }

func columnWidths(width, count int) []int {
	widths := make([]int, count)
	available := width - (count-1)*columnGap
	for i := range widths {
		widths[i] = available / (count - i)
		available -= widths[i]
	}
	return widths
}

type chartBand struct {
	series []graph
	widths []int
	levels int
}

func (m model) activityBands(width, height int, graphs []graph) []chartBand {
	columns := 1
	if width >= activityPairAt {
		columns = 2
	}
	minimum := 3
	if m.useUnicode() && columns == 2 {
		minimum = 1
	}
	var bands []chartBand
	flexible := 0
	for i := 0; i < len(graphs); i += columns {
		series := graphs[i:min(i+columns, len(graphs))]
		band := chartBand{series: series, widths: columnWidths(width, len(series))}
		heading := 0
		for j, g := range series {
			heading = max(heading, len(m.graphHeading(g, band.widths[j])))
			if m.hasHistory(g.id) {
				band.levels = minimum
			}
		}
		height -= heading + max(1, band.levels)
		if band.levels > 0 {
			flexible++
		}
		bands = append(bands, band)
	}
	for i := range bands {
		if bands[i].levels > 0 {
			extra := max(0, height) / flexible
			bands[i].levels += extra
			height -= extra
			flexible--
		}
	}
	return bands
}

func joinColumns(left, right []string, leftWidth int) []string {
	result := make([]string, max(len(left), len(right)))
	for i := range result {
		a, b := "", ""
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		result[i] = pad(a, leftWidth) + textGap + b
	}
	return result
}

type panelID int

const (
	cpuPanel panelID = iota
	memoryPanel
	gpuPanel
	storagePanel
	activityPanel
	hostPanel
	panelCount
)

type panelRange struct{ start, end int }

type dashboardView struct {
	rows      []string
	positions [panelCount]panelRange
}

func (v *dashboardView) add(gap int, rows []string, ids ...panelID) {
	if len(v.rows) > 0 && gap > 0 {
		v.rows = append(v.rows, "")
	}
	start := len(v.rows)
	v.rows = append(v.rows, rows...)
	for _, id := range ids {
		v.positions[id] = panelRange{start, len(v.rows)}
	}
}

func (v dashboardView) reveal(id panelID, offset, height int) int {
	bounds := v.positions[id]
	if bounds.end == 0 {
		return 0
	}
	end := min(bounds.end, bounds.start+height)
	if offset > bounds.start {
		offset = bounds.start
	} else if offset+height < end {
		offset = end - height
	}
	return scrollOffset(offset, len(v.rows), height)
}

func scrollOffset(offset, length, height int) int {
	return min(max(0, offset), max(0, length-height))
}

func wrapFields(width int, fields ...string) []string {
	var rows []string
	row := ""
	for _, field := range fields {
		if field == "" {
			continue
		}
		if row != "" && ansi.StringWidth(row)+len(textGap)+ansi.StringWidth(field) > width {
			rows = append(rows, row)
			row = ""
		}
		if row != "" {
			row += textGap
		}
		row += field
	}
	if row != "" {
		rows = append(rows, row)
	}
	return rows
}
