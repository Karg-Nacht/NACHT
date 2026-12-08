// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"os"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func terminalUnicode(enabled bool) bool {
	return unicodeForTerminal(enabled, os.Getenv, nativeUnicode)
}

func unicodeForTerminal(enabled bool, getenv func(string) string, native func() bool) bool {
	term := strings.ToLower(getenv("TERM"))
	if !enabled || term == "dumb" || term == "linux" {
		return false
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if locale := strings.ToLower(getenv(key)); locale != "" {
			return strings.Contains(locale, "utf-8") || strings.Contains(locale, "utf8")
		}
	}
	return getenv("WT_SESSION") != "" || native()
}

func (m model) glyph(s, ascii string) string {
	if m.useUnicode() {
		return s
	}
	return ascii
}

func (m model) useUnicode() bool {
	return m.unicode && m.app.Settings.General.UseUnicode
}

var asciiPunctuation = strings.NewReplacer(" · ", " | ", "°C", " C", "…", ".", "–", "-", "—", "-")

// The fallback also covers names supplied by the operating system. Preserve
// ANSI sequences and the cell widths of externally supplied text.
func asciiRow(row string, keepGraphGlyphs bool) string {
	if len(row) == utf8.RuneCountInString(row) {
		return row
	}
	row = asciiPunctuation.Replace(row)
	var b strings.Builder
	b.Grow(len(row))
	var state byte
	for len(row) > 0 {
		sequence, width, n, next := ansi.DecodeSequence(row, state, nil)
		if n == 0 {
			break
		}
		if len(sequence) == 1 || sequence[0] == '\x1b' ||
			(keepGraphGlyphs && (sequence == graphSquare || sequence == graphAxis)) {
			b.WriteString(sequence)
		} else {
			for range width {
				b.WriteByte('?')
			}
		}
		row, state = row[n:], next
	}
	return b.String()
}
