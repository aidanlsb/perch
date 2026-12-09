package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func padTrunc(s string, w int) string {
	s = truncate(s, w)
	pad := w - lipgloss.Width(s)
	if pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

func truncate(s string, w int) string {
	return truncateTo(s, w, "…")
}

func truncateTo(s string, w int, ellipsis string) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if ellipsis == "" {
		ellipsis = "…"
	}
	ew := lipgloss.Width(ellipsis)
	if w <= ew {
		return ansi.Truncate(ellipsis, w, "")
	}
	return ansi.Truncate(s, w, ellipsis)
}

func truncateLeft(s string, w int, ellipsis string) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if ellipsis == "" {
		ellipsis = "…"
	}
	ew := lipgloss.Width(ellipsis)
	if w <= ew {
		return ansi.Truncate(ellipsis, w, "")
	}
	plain := ansi.Strip(s)
	keep := w - ew
	start := max(0, lipgloss.Width(plain)-keep)
	return ellipsis + cellsFrom(plain, start)
}

func markPreviewLine(s string, width int) string {
	plain := strings.TrimRight(ansi.Strip(s), " ")
	trim := strings.TrimLeft(plain, " \t")
	lead := lipgloss.Width(plain) - lipgloss.Width(trim)
	if strings.HasPrefix(trim, "▸") {
		return truncateTo(plain, width, "…")
	}
	rest := trim
	if r, sz := utf8.DecodeRuneInString(trim); sz > 0 {
		switch r {
		case '•', '‣', '●', '○', '–', '—':
			rest = trim[sz:]
		}
	}
	marked := strings.Repeat(" ", lead) + "▸" + rest
	if lipgloss.Width(marked) > width {
		return truncateTo(marked, width, "…")
	}
	return marked
}

func windowLines(s string, offset, height, width int) string {
	return windowLinesSpan(s, offset, height, width, -1, -1)
}

func windowLinesSpan(s string, offset, height, width, markStart, markEnd int) string {
	lines := strings.Split(s, "\n")
	if offset < 0 {
		offset = 0
	}
	if offset > len(lines) {
		offset = max(0, len(lines)-1)
	}
	end := min(len(lines), offset+height)
	slice := lines[offset:end]
	marked := markStart >= 0 && markEnd >= markStart
	for i := range slice {
		hit := marked && offset+i >= markStart && offset+i <= markEnd
		if hit {
			slice[i] = paintRow(markPreviewLine(slice[i], width), width, styleRowSel, "…")
			continue
		}
		slice[i] = truncate(slice[i], width)
	}
	for len(slice) < height {
		slice = append(slice, "")
	}
	return strings.Join(slice, "\n")
}
