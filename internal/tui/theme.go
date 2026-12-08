// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Explicit fallbacks maintain legibility when there are only 16 colors.
// A black canvas keeps the foreground readable in 16-color terminals.
func color(rgb, indexed, basic string) lipgloss.CompleteColor {
	return lipgloss.CompleteColor{TrueColor: rgb, ANSI256: indexed, ANSI: basic}
}

var (
	background = color("#0B100D", "233", "0")
	panelBG    = color("#111813", "234", "")
	raisedBG   = color("#172019", "235", "")
	border     = color("#344139", "238", "8")
	primary    = color("#D0D9D0", "188", "7")
	secondary  = color("#A0ADA1", "145", "7")
	metadata   = color("#77857A", "109", "7")
	green      = color("#91B89A", "151", "10")
	track      = color("#526F59", "65", "8")
	amber      = color("#D4B16E", "179", "11")
	red        = color("#D47777", "174", "9")

	surface       = lipgloss.NewStyle().Background(background).Foreground(primary)
	panelStyle    = lipgloss.NewStyle().Background(panelBG).Foreground(primary)
	bandStyle     = lipgloss.NewStyle().Background(raisedBG).Foreground(primary)
	brand         = lipgloss.NewStyle().Foreground(primary).Bold(true)
	sectionText   = lipgloss.NewStyle().Foreground(green).Bold(true)
	panelTitle    = lipgloss.NewStyle().Foreground(primary).Bold(true)
	metricText    = lipgloss.NewStyle().Foreground(primary).Bold(true)
	secondaryText = lipgloss.NewStyle().Foreground(secondary)
	muted         = lipgloss.NewStyle().Foreground(metadata)
	line          = lipgloss.NewStyle().Foreground(border)
	meterTrack    = lipgloss.NewStyle().Foreground(track)
	accent        = lipgloss.NewStyle().Foreground(green)
	warn          = lipgloss.NewStyle().Foreground(amber)
	bad           = lipgloss.NewStyle().Foreground(red)
	activeTab     = lipgloss.NewStyle().Foreground(green).Background(raisedBG).Bold(true)
	focus         = lipgloss.NewStyle().Foreground(green).Background(raisedBG).Bold(true)
	shortcut      = lipgloss.NewStyle().Foreground(secondary).Bold(true)
)

const (
	panelInset = 1
	columnGap  = 2
	textGap    = "  "
)

func clip(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(text, width, "")
}

func pad(text string, width int) string {
	text = clip(text, width)
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func padLeft(text string, width int) string {
	text = clip(text, width)
	return strings.Repeat(" ", max(0, width-ansi.StringWidth(text))) + text
}

func alignEnds(left, right string, width int) string {
	return pad(left, width-ansi.StringWidth(right)) + right
}

type rowPainter string

func painter(style lipgloss.Style) rowPainter {
	prefix, _, _ := strings.Cut(style.Render(" "), " ")
	return rowPainter(prefix)
}

func (p rowPainter) row(row string, width int) string {
	row = pad(row, width)
	if p == "" {
		return row
	}
	const reset = "\x1b[0m"
	// Restore the containing surface after a styled cell.
	prefix := string(p)
	return prefix + strings.ReplaceAll(row, reset, reset+prefix) + reset
}

func section(name, meta string) string {
	title := sectionText.Render(name)
	if meta != "" {
		return title + textGap + muted.Render(meta)
	}
	return title
}
