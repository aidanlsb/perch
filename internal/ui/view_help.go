package ui

import (
	"strings"
)

func (m Model) viewHelp() string {
	want := helpSectionsFor(m)
	var b strings.Builder
	writeHelpSection := func(title string, body string) {
		if strings.TrimSpace(body) == "" {
			return
		}
		b.WriteString(styleSectionTitle.Render(title) + "\n")
		b.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			b.WriteByte('\n')
		}
	}
	if acts := m.paneActions(); len(acts) > 0 {
		var sb strings.Builder
		for _, a := range acts {
			keys := padTrunc(a.Key, 26)
			desc := a.Label
			switch {
			case a.IsInvoke():
				desc += "  " + a.Invoke
			case a.OpenQuery() != "":
				desc += "  open query"
			case a.OpenView() != "":
				desc += "  open view"
			}
			sb.WriteString(styleKey.Render(keys) + "  " + styleDim.Render(desc) + "\n")
		}
		writeHelpSection("this view", sb.String())
	}
	for _, sec := range []string{"home", "browse", "note", "new", "schema", "global", "focus"} {
		if !want[sec] {
			continue
		}
		var sb strings.Builder
		for _, bind := range Keymap {
			if bind.Section != sec {
				continue
			}
			if sec == "browse" && bind.Keys == "esc" {
				continue
			}
			keys := padTrunc(bind.Keys, 26)
			sb.WriteString(styleKey.Render(keys) + "  " + styleDim.Render(bind.Desc) + "\n")
		}
		writeHelpSection(sec, sb.String())
	}
	lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	h := max(6, m.height-4)
	off := m.helpOff
	if off > len(lines)-h {
		off = max(0, len(lines)-h)
	}
	if off < 0 {
		off = 0
	}
	end := min(len(lines), off+h)
	body := strings.Join(lines[off:end], "\n")
	w := min(84, max(40, m.width))
	return m.modalFrame("keys "+m.g().Dot+" "+m.helpTitleLabel(), body, w)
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
