package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/termesc"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	return termesc.ForTUI(m.view())
}

func (m Model) view() string {
	if m.width <= 0 {
		return "perch"
	}
	header := m.viewHeader()
	footer := m.viewFooter()
	bodyH := max(1, m.height-lipgloss.Height(header)-lipgloss.Height(footer))
	var body string
	switch {
	case m.screen == kindNote && m.note != nil:
		body = m.viewNote(bodyH)
	case m.screen == kindHome:
		body = m.viewHome(bodyH)
	default:
		body = m.viewBrowse(bodyH)
	}
	frame := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	switch m.overlay {
	case overlayHelp:
		return overlayOn(frame, m.width, m.height, m.viewHelp())
	case overlayPicker:
		return overlayOn(frame, m.width, m.height, m.viewPicker())
	case overlayDate:
		return overlayOn(frame, m.width, m.height, m.viewDatePicker())
	case overlayRQL:
		return overlayOn(frame, m.width, m.height, m.viewRQL())
	case overlayArgs:
		return overlayOn(frame, m.width, m.height, m.viewArgs())
	case overlaySave:
		return overlayOn(frame, m.width, m.height, m.viewSave())
	case overlayPrompt:
		return overlayOn(frame, m.width, m.height, m.viewPrompt())
	case overlayConfirm:
		return overlayOn(frame, m.width, m.height, m.viewConfirm())
	case overlayWhich:
		return overlayOn(frame, m.width, m.height, m.viewWhich())
	case overlayForm:
		return overlayOn(frame, m.width, m.height, m.viewCreateForm())
	case overlaySearch:
		return frame
	}
	return frame
}

func (m Model) viewHeader() string {
	g := m.g()
	brand := styleHeader.Render(g.Brand)
	right := m.vantageStatus()
	rightW := lipgloss.Width(right)
	brandW := lipgloss.Width(brand)
	trailBudget := max(6, m.width-brandW-rightW-4)
	trail := styleMuted.Render(formatBreadcrumbG(g, m.breadcrumbs(), trailBudget))
	left := brand + "  " + trail
	gap := m.width - lipgloss.Width(left) - rightW
	if gap < 1 {
		need := lipgloss.Width(left) + rightW + 1 - m.width
		if need > 0 && trailBudget-need >= 4 {
			trail = styleMuted.Render(formatBreadcrumbG(g, m.breadcrumbs(), trailBudget-need))
			left = brand + "  " + trail
			gap = m.width - lipgloss.Width(left) - rightW
		}
		if gap < 0 {
			left = truncateTo(left, max(0, m.width-rightW-1), g.Ellipsis)
			gap = m.width - lipgloss.Width(left) - rightW
		}
		if gap < 0 {
			return truncateTo(left+right, m.width, g.Ellipsis)
		}
	}
	line := left + strings.Repeat(" ", gap) + right
	if w := lipgloss.Width(line); w < m.width {
		line += strings.Repeat(" ", m.width-w)
	}
	return line
}

func (m Model) vantageStatus() string {
	g := m.g()
	var parts []string
	if m.overlay == overlaySearch || m.searchQ != "" {
		s := "/" + m.searchQ
		if m.overlay == overlaySearch {
			s += g.Thumb
		}
		if n := len(m.searchHits); n > 0 && m.searchQ != "" {
			s += fmt.Sprintf("  %d/%d", m.searchAt+1, n)
		}
		parts = append(parts, styleHeader.Render(s))
	}
	if (m.loading || m.previewLoading) && m.overlay == overlayNone {
		parts = append(parts, styleMuted.Render(m.spinGlyph()+" loading"))
	}
	chipW := max(16, m.width/3)
	if m.created.id != "" && m.overlay == overlayNone {
		msg := "created " + m.created.id + "  enter open  e edit"
		parts = append(parts, toastStyle(toastOK).Render(truncateTo(msg, max(chipW, m.width/2), g.Ellipsis)))
	} else if m.toastLeft > 0 && m.toastText != "" {
		parts = append(parts, toastStyle(m.toastKind).Render(truncateTo(m.toastText, chipW, g.Ellipsis)))
	} else if m.errMsg != "" && m.overlay == overlayNone {
		parts = append(parts, styleErr.Render(truncateTo(m.errMsg, max(chipW, m.width/2), g.Ellipsis)))
	} else if len(m.cfgWarnings) > 0 && m.overlay == overlayNone {
		warnW := max(24, m.width/2)
		if len(parts) > 0 {
			warnW = chipW
		}
		parts = append(parts, styleWarn.Render(truncateLeft(m.cfgWarnings[0], warnW, g.Ellipsis)))
	}
	if live := m.liveBadge(); live != "" {
		parts = append(parts, live)
	}
	return strings.Join(parts, "  ")
}

func toastStyle(kind string) lipgloss.Style {
	switch kind {
	case toastOK:
		return styleOk
	case toastErr:
		return styleErr
	case toastWarn:
		return styleWarn
	default:
		return styleStatus
	}
}

func (m Model) liveBadge() string {
	if m.pollInterval <= 0 {
		return ""
	}
	g := m.g()
	if m.liveErr != "" {
		return styleWarn.Render(g.Live + " " + m.liveErr)
	}
	if m.revGeneration != "" {
		return styleOk.Render(g.Live + " live")
	}
	return styleDim.Render(g.Live)
}

func (m Model) viewFooter() string {
	return styleHintLine(footerKeys(m), m.width)
}

func (m Model) viewBrowse(height int) string {
	if m.zoomed {
		switch m.zoomTarget() {
		case focusPreview:
			return m.viewPreview(m.width, height)
		default:
			return m.viewPaneBox(m.viewByID(m.zoomTarget()), m.width, height, true)
		}
	}
	if pw := m.previewPaneWidth(); pw > 0 {
		mainW := max(12, m.width-pw)
		main := m.viewTree(m.tree, mainW, height)
		prev := m.viewPreview(pw, height)
		return lipgloss.JoinHorizontal(lipgloss.Top, main, prev)
	}
	return m.viewTree(m.tree, m.width, height)
}

func (m Model) previewPaneWidth() int {
	if !m.previewOn {
		return 0
	}
	if m.width < 56 {
		return 0
	}
	pw := max(previewMinW, m.width*2/5)
	if pw > m.width-16 {
		pw = max(previewMinW, m.width/3)
	}
	if m.width-pw < 16 {
		return 0
	}
	return pw
}

func (m Model) viewTree(n layoutTree, width, height int) string {
	if n.split == "" || len(n.kids) == 0 {
		id := n.id
		if id == "" && len(m.panes) == 1 {
			id = m.panes[0].id
		}
		return m.viewPaneBox(m.viewByID(id), width, height, m.focus == id)
	}
	sizes := splitSizes(splitAxis(n.split, width, height), len(n.kids))
	parts := make([]string, 0, len(n.kids))
	for i, kid := range n.kids {
		if n.split == "col" {
			parts = append(parts, m.viewTree(kid, width, sizes[i]))
		} else {
			parts = append(parts, m.viewTree(kid, sizes[i], height))
		}
	}
	if n.split == "col" {
		return lipgloss.JoinVertical(lipgloss.Left, parts...)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (m Model) viewPaneBox(v *viewState, width, height int, focused bool) string {
	innerW := max(1, width-2)
	innerH := max(1, height-2)
	return m.frameBox(m.viewPane(v, innerW, innerH, focused), width, height, m.paneHeader(v, focused), focused, m.paneScroll(v, innerH))
}

func (m Model) viewPane(v *viewState, width, height int, focused bool) string {
	if v == nil {
		return styleMuted.Render("empty" + m.g().Dot + " Space Space to navigate")
	}
	if v.loading && len(v.objects) == 0 {
		return styleMuted.Render(m.spinGlyph() + " loading")
	}
	switch v.spec.Kind {
	case kindBoard:
		return m.viewBoard(v, width, height, focused)
	case kindDate:
		return m.viewDate(v, width, height, focused)
	default:
		return m.viewList(v, width, height, focused)
	}
}

func (m Model) paneHeader(v *viewState, focused bool) string {
	if v == nil {
		return "empty"
	}
	name := v.sourceLabel
	if v.viewName != "" {
		name = v.viewName
	}
	if name == "" {
		name = v.id
	}
	if focused {
		name = m.g().Cursor + " " + name
	}
	var parts []string
	parts = append(parts, name)
	if v.bind != "" {
		parts = append(parts, m.bindingSightline(v))
	}
	kind := v.spec.Kind
	if kind == "" {
		kind = kindList
	}
	badge := kind
	if kind == kindDate && v.granularity != "" {
		badge += " / " + v.granularity
	}
	if strings.TrimSpace(v.spec.Filter) != "" || (m.searchQ != "" && focused) {
		badge += " *"
	}
	parts = append(parts, badge)
	parts = append(parts, m.paneCount(v))
	if n := v.markCount(); n > 0 {
		parts = append(parts, fmt.Sprintf("%d selected", n))
	}
	return strings.Join(parts, " "+m.g().Dot+" ")
}

func (m Model) bindingSightline(v *viewState) string {
	if v == nil || v.bind == "" {
		return ""
	}
	d := m.viewByID(v.bind)
	arrow := m.g().Sight
	if d == nil {
		return arrow + " " + v.bind
	}
	if sel := d.selectedObject(); sel != nil {
		title := strings.TrimSpace(m.displayTitle(*sel))
		if title == "" {
			title = sel.ID
		}
		if title != "" {
			return arrow + " " + title
		}
	}
	label := d.sourceLabel
	if d.viewName != "" {
		label = d.viewName
	}
	if label == "" {
		label = d.id
	}
	return arrow + " " + label
}

func (m Model) paneCount(v *viewState) string {
	if v == nil {
		return "0"
	}
	switch v.spec.Kind {
	case kindBoard:
		n := 0
		for _, c := range v.board {
			n += len(c.Items)
		}
		return fmt.Sprintf("%d", n)
	case kindDate:
		n := 0
		for _, c := range v.dateCols {
			n += len(c.Items)
		}
		if n == 0 {
			return "0"
		}
		cur := 0
		for i := 0; i < v.dateSec && i < len(v.dateCols); i++ {
			cur += len(v.dateCols[i].Items)
		}
		cur += v.dateRow + 1
		return fmt.Sprintf("%d/%d", clamp(cur, 1, n), n)
	default:
		n := len(v.filtered)
		if n == 0 {
			return "0"
		}
		return fmt.Sprintf("%d/%d", v.listCur+1, n)
	}
}

func (m Model) paneScroll(v *viewState, innerH int) scrollState {
	if v == nil || innerH < 1 {
		return scrollState{}
	}
	switch v.spec.Kind {
	case kindBoard:
		return scrollState{}
	case kindDate:
		total := 0
		cur := 0
		for si, sec := range v.dateCols {
			if si == v.dateSec {
				cur = total + 1 + v.dateRow
			}
			total += 1 + len(sec.Items)
		}
		off := 0
		if cur >= innerH {
			off = cur - innerH + 1
		}
		return scrollState{offset: off, total: total, view: innerH}
	default:
		n := len(v.filtered) + 1
		off := v.listOff
		if v.listCur < off {
			off = v.listCur
		}
		if v.listCur >= off+innerH-1 {
			off = v.listCur - (innerH - 2)
		}
		if off < 0 {
			off = 0
		}
		return scrollState{offset: off, total: n, view: innerH}
	}
}
