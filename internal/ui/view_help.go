package ui

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewHelp() string {
	want := helpSectionsFor(m)
	w := max(40, m.width)
	innerW := max(20, w-4)
	cols := 1
	if innerW >= 100 {
		cols = 2
	}
	if innerW >= 160 {
		cols = 3
	}
	colW := innerW
	if cols > 1 {
		colW = (innerW - (cols-1)*2) / cols
	}

	var sections []helpBlock
	if acts := m.paneActions(); len(acts) > 0 {
		var lines []string
		for _, a := range acts {
			desc := a.Label
			switch {
			case a.IsInvoke():
				desc += "  " + a.Invoke
			case a.OpenQuery() != "":
				desc += "  open query"
			case a.OpenView() != "":
				desc += "  open view"
			}
			lines = append(lines, formatHelpLines(a.Key, desc, colW)...)
		}
		sections = append(sections, helpBlock{title: "this view", lines: lines})
	}
	for _, sec := range []string{"home", "browse", "note", "new", "schema", "global", "focus", "create"} {
		if !want[sec] {
			continue
		}
		var lines []string
		for _, bind := range Keymap {
			if bind.Section != sec || bind.NoHelp {
				continue
			}
			lines = append(lines, formatHelpLines(bind.Keys, bind.Desc, colW)...)
		}
		if len(lines) > 0 {
			sections = append(sections, helpBlock{title: sec, lines: lines})
		}
	}

	bodyLines := renderHelpColumns(sections, cols, colW)
	h := max(6, m.height-4)
	off := m.helpOff
	if off > len(bodyLines)-h {
		off = max(0, len(bodyLines)-h)
	}
	if off < 0 {
		off = 0
	}
	end := min(len(bodyLines), off+h)
	body := strings.Join(bodyLines[off:end], "\n")
	return m.modalFrame("keys "+m.g().Dot+" "+m.helpTitleLabel(), body, w)
}

type helpBlock struct {
	title string
	lines []string
}

func formatHelpLines(keys, desc string, colW int) []string {
	keyW := 26
	if colW < 48 {
		keyW = min(18, max(8, colW/3))
	}
	descW := max(8, colW-keyW-2)
	wrapped := wrapWords(desc, descW)
	if len(wrapped) == 0 {
		wrapped = []string{""}
	}
	out := make([]string, 0, len(wrapped))
	for i, line := range wrapped {
		if i == 0 {
			out = append(out, styleKey.Render(padTrunc(keys, keyW))+"  "+styleDim.Render(line))
			continue
		}
		out = append(out, strings.Repeat(" ", keyW+2)+styleDim.Render(line))
	}
	return out
}

func renderHelpColumns(sections []helpBlock, cols, colW int) []string {
	if cols <= 1 {
		var out []string
		for i, sec := range sections {
			if i > 0 {
				out = append(out, "")
			}
			out = append(out, styleSectionTitle.Render(sec.title))
			out = append(out, sec.lines...)
		}
		return out
	}
	var flat []string
	for i, sec := range sections {
		if i > 0 {
			flat = append(flat, "")
		}
		flat = append(flat, styleSectionTitle.Render(sec.title))
		flat = append(flat, sec.lines...)
	}
	n := len(flat)
	if n == 0 {
		return nil
	}
	rows := (n + cols - 1) / cols
	out := make([]string, 0, rows)
	gap := "  "
	for r := 0; r < rows; r++ {
		var parts []string
		for c := 0; c < cols; c++ {
			i := c*rows + r
			cell := ""
			if i < n {
				cell = flat[i]
			}
			parts = append(parts, padToWidth(cell, colW))
		}
		out = append(out, strings.Join(parts, gap))
	}
	return out
}

func padToWidth(s string, w int) string {
	pad := w - lipgloss.Width(s)
	if pad > 0 {
		return s + strings.Repeat(" ", pad)
	}
	return s
}

func wrapWords(s string, width int) []string {
	s = strings.TrimSpace(s)
	if width <= 0 || s == "" {
		if s == "" {
			return nil
		}
		return []string{s}
	}
	if lipgloss.Width(s) <= width {
		return []string{s}
	}
	words := strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) })
	var lines []string
	var cur string
	for _, w := range words {
		if cur == "" {
			cur = w
			continue
		}
		next := cur + " " + w
		if lipgloss.Width(next) <= width {
			cur = next
			continue
		}
		lines = append(lines, cur)
		cur = w
		for lipgloss.Width(cur) > width {
			cut := truncate(cur, width)
			lines = append(lines, cut)
			cur = strings.TrimPrefix(cur, strings.TrimSuffix(cut, "…"))
			cur = strings.TrimSpace(cur)
			if cur == "" {
				break
			}
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func (m Model) helpTitleLabel() string {
	switch m.screen {
	case kindNote:
		return "note"
	case kindHome:
		return "home"
	}
	if v := m.focusedView(); v != nil {
		if v.viewName != "" {
			return v.viewName
		}
		if v.sourceLabel != "" {
			return v.sourceLabel
		}
	}
	return "browse"
}
