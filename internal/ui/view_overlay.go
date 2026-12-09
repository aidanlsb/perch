package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) pickerTitle() string {
	title := "types"
	switch m.pickerKind {
	case pickerNav:
		title = "navigate"
	case pickerQueries:
		title = "saved queries"
	case pickerNotes:
		title = "notes"
	case pickerViews:
		title = "views & layouts"
	case pickerSearch:
		title = "search"
	case pickerActions:
		title = "actions"
	case pickerTrash:
		title = "trash"
	case pickerFields:
		title = "fields"
	case pickerValues:
		title = "value"
	case pickerRefs:
		title = "ref"
	case pickerTraits:
		title = "traits"
	}
	nHit := len(m.pickerHit)
	nAll := len(m.pickerAll)
	if nAll > 0 {
		title += fmt.Sprintf("  %d/%d", nHit, nAll)
	} else if nHit > 0 {
		title += fmt.Sprintf("  %d", nHit)
	}
	return title
}

func (m Model) viewPicker() string {
	rowW := min(64, max(36, m.width-8))
	var b strings.Builder
	b.WriteString(styleHeader.Render(m.g().Cursor+" ") + m.pickerQ + m.g().Thumb + "\n")
	if len(m.pickerHit) == 0 {
		b.WriteString(styleDim.Render("no matches — try another query"))
	}
	maxRows := max(6, min(16, m.height-8))
	start := 0
	if m.pickerCur >= maxRows {
		start = m.pickerCur - maxRows + 1
	}
	end := min(len(m.pickerHit), start+maxRows)
	for i := start; i < end; i++ {
		it := m.pickerHit[i]
		sel := i == m.pickerCur
		line := pickerRowLineG(m.g(), it, rowW, sel)
		if sel {
			b.WriteString(styleNavSel.Width(rowW).Render(line))
		} else {
			b.WriteString(styleNav.Width(rowW).Render(line))
		}
		b.WriteByte('\n')
	}
	return m.modalFrame(m.pickerTitle(), strings.TrimRight(b.String(), "\n"), min(68, m.width-4))
}

func pickerRowLineG(g glyphSet, it pickItem, width int, selected bool) string {
	label := it.Label
	if selected {
		label = g.Cursor + " " + label
	} else {
		label = "  " + label
	}
	badge := it.Sub
	if badge == "" || badge == it.Label {
		return truncateTo(label, width, g.Ellipsis)
	}
	bw := lipgloss.Width(badge)
	avail := width - bw - 1
	if avail < 8 {
		return truncateTo(label+"  "+badge, width, g.Ellipsis)
	}
	label = truncateTo(label, avail, g.Ellipsis)
	gap := max(1, avail-lipgloss.Width(label))
	return label + strings.Repeat(" ", gap) + styleDim.Render(badge)
}

func (m Model) viewDatePicker() string {
	p := m.datePick
	if p.today.IsZero() {
		today := m.todayTime()
		cur := today
		if t, ok := parseDailyID(m.dateCur); ok {
			cur = t
		}
		p = newDatePicker(today, cur, time.Time{}, "date", "")
	}
	title := strings.TrimSpace(p.prompt)
	if title == "" {
		switch m.datePurpose {
		case "value", "input":
			title = "date"
		default:
			title = "daily"
		}
	}
	body := p.view(m.g(), min(64, m.width-6))
	return m.modalFrame(title, body, min(64, m.width-4))
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func (m Model) viewSave() string {
	body := styleHeader.Render(m.g().Cursor+" ") + m.saveName + m.g().Thumb
	return m.modalFrame("save view as", body, min(48, m.width-4))
}

func (m Model) viewPrompt() string {
	label := m.mut.promptLabel
	if label == "" {
		label = "value"
	}
	body := styleHeader.Render(m.g().Cursor+" ") + m.mut.promptBuf + m.g().Thumb
	if err := strings.TrimSpace(m.mut.inputErr); err != "" {
		body += "\n" + styleErr.Render(err)
	}
	return m.modalFrame(label, body, min(56, m.width-4))
}

func (m Model) viewConfirm() string {
	title := "confirm"
	switch {
	case m.mut.resultOnly:
		title = "result"
		if strings.Contains(m.mut.confirmText, "failed") {
			title = "partial failure"
		}
	case m.mut.dryRun:
		title = "dry-run"
	}
	body := strings.ReplaceAll(m.mut.confirmText, " [enter/esc]", "")
	body = strings.TrimSuffix(body, "[enter/esc]")
	return m.modalFrame(title, strings.TrimSpace(body), min(64, m.width-4))
}

func (m Model) viewRQL() string {
	body := styleHeader.Render(m.g().Cursor+" ") + m.rql + m.g().Thumb
	return m.modalFrame("query", body, min(64, m.width-4))
}

func (m Model) viewArgs() string {
	name := ""
	if m.argsQuery != nil {
		name = m.argsQuery.Name
	}
	arg := ""
	if m.argsIdx >= 0 && m.argsIdx < len(m.argsNames) {
		arg = m.argsNames[m.argsIdx]
	}
	var b strings.Builder
	for i, n := range m.argsNames {
		val := m.argsVals[n]
		cur := i == m.argsIdx
		if cur {
			val = m.argsBuf + "█"
		}
		line := n + ": " + val
		if cur {
			line = m.g().Cursor + " " + line
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	if arg != "" {
		b.WriteString(styleDim.Render(fmt.Sprintf("%d/%d  %s", m.argsIdx+1, len(m.argsNames), arg)))
	}
	title := "args"
	if name != "" {
		title = "args · " + name
	}
	return m.modalFrame(title, strings.TrimRight(b.String(), "\n"), min(64, m.width-4))
}

func (m Model) viewWhich() string {
	g := m.g()
	title := string(m.which)
	if title == "" {
		title = "keys"
	}
	rowW := min(56, max(36, m.width-8))
	var b strings.Builder
	for _, it := range m.whichItems() {
		key := padTrunc(it.Key, 3)
		line := styleKey.Render(key) + "  " + it.Label
		if it.Sub != "" {
			avail := rowW - lipgloss.Width(it.Key) - 4 - lipgloss.Width(it.Label)
			if avail > 4 {
				line += strings.Repeat(" ", max(1, avail-lipgloss.Width(it.Sub))) + styleDim.Render(it.Sub)
			}
		}
		b.WriteString(truncateTo(line, rowW, g.Ellipsis) + "\n")
	}
	return m.modalFrame(title, strings.TrimRight(b.String(), "\n"), min(60, m.width-4))
}

func (m Model) viewCreateForm() string {
	g := m.g()
	rowW := min(56, max(36, m.width-8))
	title := "create"
	if m.form.typeName != "" {
		title += " · " + m.form.typeName
	}
	if m.form.templateID != "" {
		title += " · template " + m.form.templateID
	}
	maxRows := max(6, min(14, m.height-10))
	off := m.form.off
	if m.form.cursor >= off+maxRows {
		off = m.form.cursor - maxRows + 1
	}
	if m.form.cursor < off {
		off = m.form.cursor
	}
	if off < 0 {
		off = 0
	}
	end := min(len(m.form.rows), off+maxRows)
	var b strings.Builder
	for i := off; i < end; i++ {
		row := m.form.rows[i]
		sel := i == m.form.cursor
		label := row.label
		if row.required {
			label += "*"
		}
		val := row.value
		if strings.TrimSpace(val) == "" {
			val = "—"
		}
		typ := row.schema.Type
		if row.synthetic {
			typ = "title"
		}
		right := val
		if typ != "" {
			right = val + "  " + typ
		}
		inner := max(8, rowW-1)
		line := pickerRowLineG(g, pickItem{Label: label, Sub: right}, inner, sel)
		if sel {
			b.WriteString(styleNavSel.Width(rowW).Render(line))
		} else {
			b.WriteString(styleNav.Width(rowW).Render(line))
		}
		b.WriteByte('\n')
	}
	if err := strings.TrimSpace(m.form.err); err != "" {
		b.WriteString(styleErr.Render(truncateTo(err, rowW, g.Ellipsis)))
	} else if err := strings.TrimSpace(m.errMsg); err != "" && m.overlay == overlayForm {
		b.WriteString(styleErr.Render(truncateTo(err, rowW, g.Ellipsis)))
	}
	return m.modalFrame(title, strings.TrimRight(b.String(), "\n"), min(60, m.width-4))
}
