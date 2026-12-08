// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"nacht/internal/config"
)

const (
	graphSquare = "■"
	graphAxis   = "│"
)

func (m model) unicodeGraphs() bool {
	return m.app.Settings.Interface.Graphs.GlyphMode != config.GraphASCII
}

type graphScale struct {
	max   float64
	label string
}

func scaleFor(id seriesID, unicode bool) graphScale {
	if id == temperatureHistory {
		if unicode {
			return graphScale{120, "0–120 °C"}
		}
		return graphScale{120, "0-120 C"}
	}
	if unicode {
		return graphScale{100, "0–100%"}
	}
	return graphScale{100, "0-100%"}
}

func (m model) graphHeading(g graph, width int) []string {
	unicode := m.unicodeGraphs()
	scale := scaleFor(g.id, unicode)
	label := g.label
	if width < 24 && g.id == temperatureHistory {
		label = "Temp"
	}
	value := number(g.current)
	if !unicode {
		value = asciiPunctuation.Replace(value)
	}
	title := secondaryText.Render(label) + textGap + metricText.Render(value)
	span := muted.Render(scale.label)
	if ansi.StringWidth(title)+ansi.StringWidth(span)+2 <= width {
		return []string{alignEnds(title, span, width)}
	}
	return []string{clip(title, width), span}
}

func (m model) graphChart(g graph, width, levels int) []string {
	rows := m.graphHeading(g, width)
	if levels == 0 || !m.hasHistory(g.id) {
		return append(rows, muted.Render("No samples"))
	}
	plot := m.plotHistory(g.id, max(1, width-1), levels)
	axis := "|"
	if plot.unicode {
		axis = graphAxis
	}
	for y := range levels {
		rows = append(rows, line.Render(axis)+pad(plot.row(y), width-1))
	}
	return rows
}

func (m model) hasHistory(id seriesID) bool {
	if m.history.size == 0 {
		return false
	}
	start := m.history.sampleAt(0).at.Add(-m.historyWindow())
	for age := 0; age < m.history.size; age++ {
		item := m.history.sampleAt(age)
		if item.at.Before(start) {
			break
		}
		if item.reading(id, m.gpuID).valid {
			return true
		}
	}
	return false
}

type dot struct{ x, y int }

type plotCell uint8

const (
	blankCell plotCell = iota
	historyCell
	latestCell
)

type linePlot struct {
	width, height int
	cells         []plotCell
	unicode, seen bool
}

func (m model) plotHistory(id seriesID, cols, rows int) linePlot {
	newest := time.Time{}
	if m.history.size > 0 {
		newest = m.history.sampleAt(0).at
	}
	return buildPlot(cols, rows, m.unicodeGraphs(), newest, m.historyWindow(),
		time.Duration(max(1, m.app.Settings.General.RefreshInterval))*2*time.Second, scaleFor(id, m.unicodeGraphs()).max,
		m.history.size, func(age int) (time.Time, reading) {
			sample := m.history.sampleAt(age)
			return sample.at, sample.reading(id, m.gpuID)
		})
}

func buildPlot(cols, rows int, unicode bool, newest time.Time, window, gap time.Duration, scale float64,
	count int, sample func(int) (time.Time, reading)) linePlot {
	plot := linePlot{width: cols, height: rows, cells: make([]plotCell, cols*rows), unicode: unicode}
	if count == 0 {
		return plot
	}
	width, height := cols, rows
	if plot.unicode {
		width, height = width*2, height*4
	}
	start := newest.Add(-window)
	// Missing readings and missed collection intervals both break the line.
	var previous dot
	var previousTime time.Time
	// Reverse traversal keeps the newest sample at the right edge and
	// permits an early exit as soon as we leave the visible window.
	for age := 0; age < count; age++ {
		at, reading := sample(age)
		if at.Before(start) {
			break
		}
		if !reading.valid {
			previousTime = time.Time{}
			continue
		}
		x := int(math.Round(float64(at.Sub(start)) / float64(window) * float64(width-1)))
		fraction := max(0, min(1, reading.value/scale))
		y := int(math.Round((1 - fraction) * float64(height-1)))
		point := dot{x, y}
		if !previousTime.IsZero() && previousTime.Sub(at) <= gap {
			plot.connect(point, previous)
		}
		if age == 0 {
			plot.mark(point, latestCell)
		} else {
			plot.mark(point, historyCell)
		}
		plot.seen = true
		previous, previousTime = point, at
	}
	return plot
}

func (p linePlot) mark(pt dot, cell plotCell) {
	// Keep the existing Unicode sampling grid and display its occupied
	// terminal cells as solid squares.
	if p.unicode {
		pt.x /= 2
		pt.y /= 4
	}
	index := pt.y*p.width + pt.x
	p.cells[index] = max(p.cells[index], cell)
}

func (p linePlot) connect(from, to dot) {
	dx, dy := to.x-from.x, to.y-from.y
	stepY := 1
	if dy < 0 {
		dy, stepY = -dy, -1
	}
	// Bresenham traversal between sample cells, with endpoints marked separately.
	err := dx - dy
	for from != to {
		p.mark(from, historyCell)
		twice := 2 * err
		if twice > -dy {
			err -= dy
			from.x++
		}
		if twice < dx {
			err += dx
			from.y += stepY
		}
	}
}

func (p linePlot) row(y int) string {
	glyph := "#"
	if p.unicode {
		glyph = graphSquare
	}
	var row strings.Builder
	cells := p.cells[y*p.width : (y+1)*p.width]
	for _, cell := range cells {
		switch cell {
		case blankCell:
			row.WriteByte(' ')
		case historyCell:
			row.WriteString(glyph)
		case latestCell:
			// A valid newest sample always occupies the last column.
			return meterTrack.Render(row.String()) + accent.Render(glyph)
		}
	}
	return meterTrack.Render(row.String())
}
