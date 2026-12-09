package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/aidanlsb/perch/internal/md"
	"github.com/aidanlsb/perch/internal/termesc"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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

func (m Model) viewList(v *viewState, width, height int, focused bool) string {
	if len(v.filtered) == 0 {
		return styleMuted.Render(m.emptyListHint())
	}
	g := m.g()
	cols, flex := listColumns(v.filtered, v.listFields, v.spec.Hide, m.typeSchemaFor(v))
	off := v.listOff
	if v.listCur < off {
		off = v.listCur
	}
	if v.listCur >= off+height-1 {
		off = v.listCur - (height - 2)
	}
	if off < 0 {
		off = 0
	}

	gutterW := listGutterW
	innerW := max(1, width-gutterW)
	cols, flex = trimListColumns(cols, flex, innerW)
	widths := columnWidths(v.filtered, cols, innerW, flex)
	heads := make([]string, len(cols))
	for i, c := range cols {
		h := columnHeading(c)
		if h != "" {
			h = styleColHead.Render(h)
		}
		heads[i] = h
	}
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", gutterW) + formatRow(heads, widths))
	b.WriteByte('\n')
	rows := height - 1
	end := min(len(v.filtered), off+rows)
	for i := off; i < end; i++ {
		obj := m.labeled(v.filtered[i])
		cells := rowCells(obj, cols)
		sel := i == v.listCur
		marked := v.isMarked(obj.ID)
		line := rowGutterG(g, sel, marked) + formatRowFlex(cells, widths, flex, !sel && !marked)
		st := selectStyle(sel, focused)
		if !sel && marked {
			st = styleRowIdle
		}
		if sel || marked {
			b.WriteString(paintRow(line, width, st, g.Ellipsis))
		} else {
			b.WriteString(st.Render(truncateTo(line, width, g.Ellipsis)))
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) emptyListHint() string {
	return "no objects — Space n new  Space a actions  : query"
}

func (m Model) viewBoard(v *viewState, width, height int, focused bool) string {
	if len(v.board) == 0 {
		return styleMuted.Render("no columns — set group_by on this view")
	}
	g := m.g()
	n := len(v.board)
	gutter := 1
	maxCols := max(1, (width+gutter)/(12+gutter))
	start := 0
	if v.boardCol >= maxCols {
		start = v.boardCol - maxCols + 1
	}
	end := min(n, start+maxCols)
	shown := end - start
	gutterW := gutter * max(0, shown-1)
	colW := max(10, (width-gutterW)/max(1, shown))
	metaFields := m.paneMetaFields(v)
	showMeta := colW >= 16 && len(metaFields) > 0

	var cols []string
	for i := start; i < end; i++ {
		c := v.board[i]
		active := i == v.boardCol
		headTxt := truncateTo(fmt.Sprintf("%s  %d", c.Label, len(c.Items)), colW, g.Ellipsis)
		var head string
		if active {
			head = styleBoardHead.Width(colW).Render(headTxt)
		} else {
			head = styleBoardHeadIdle.Width(colW).Render(headTxt)
		}
		var rows []string
		rows = append(rows, head)
		rows = append(rows, styleDim.Width(colW).Render(strings.Repeat(g.H, colW)))
		visible := height - 2
		off := 0
		if active && v.boardRow >= visible {
			off = v.boardRow - visible + 1
		}
		cardW := max(1, colW-1)
		for j := off; j < len(c.Items) && j-off < visible; j++ {
			sel := active && j == v.boardRow
			marked := v.isMarked(c.Items[j].ID)
			title := truncateTo(m.displayTitle(c.Items[j]), cardW, g.Ellipsis)
			line := cardGutterG(g, sel, marked) + title
			st := selectStyle(sel, focused)
			if !sel && marked {
				st = styleRowIdle
			}
			if sel || marked {
				rows = append(rows, paintRow(line, colW, st, g.Ellipsis))
			} else {
				rows = append(rows, st.Width(colW).Render(truncateTo(line, colW, g.Ellipsis)))
			}
			if showMeta && j-off+1 < visible {
				if meta := cardMeta(c.Items[j], metaFields, v.groupBy, m.displayTitle(c.Items[j])); meta != "" {
					rows = append(rows, styleDim.Width(colW).Render(truncateTo(" "+meta, colW, g.Ellipsis)))
				}
			}
		}
		if len(c.Items) == 0 {
			rows = append(rows, styleDim.Render("empty"))
		}
		cols = append(cols, lipgloss.JoinVertical(lipgloss.Left, rows...))
		if i < end-1 {
			div := styleDim.Render(g.V)
			cols = append(cols, lipgloss.NewStyle().Height(height).Render(div))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cols...)
}

func cardMeta(obj api.Object, fields []string, skip, title string) string {
	var parts []string
	for _, f := range fields {
		if f == "" || f == skip {
			continue
		}
		switch api.CanonicalColumn(f) {
		case api.ColTitle, api.ColID:
			continue
		}
		s := rowCell(obj, f)
		if s == "" || s == title {
			continue
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " · ")
}

func (m Model) paneMetaFields(v *viewState) []string {
	if v == nil {
		return nil
	}
	rows := v.filtered
	if len(rows) == 0 {
		rows = v.objects
	}
	cols, _ := listColumns(rows, v.listFields, v.spec.Hide, m.typeSchemaFor(v))
	return cols
}

func (m Model) viewDate(v *viewState, width, height int, focused bool) string {
	if len(v.dateCols) == 0 {
		return styleMuted.Render("no dates — set group_by on this view")
	}
	g := m.g()
	var lines []string
	for si, sec := range v.dateCols {
		head := fmt.Sprintf("%s %s %s %d ", strings.Repeat(g.H, 2), sec.Label, g.Dot, len(sec.Items))
		if w := lipgloss.Width(head); w < width {
			head += strings.Repeat(g.H, width-w)
		}
		lines = append(lines, styleDateHead.Width(width).Render(truncateTo(head, width, g.Ellipsis)))
		for ri, obj := range sec.Items {
			sel := si == v.dateSec && ri == v.dateRow
			marked := v.isMarked(obj.ID)
			label := rowGutterG(g, sel, marked) + m.displayTitle(obj)
			st := selectStyle(sel, focused)
			if !sel && marked {
				st = styleRowIdle
			}
			if sel || marked {
				lines = append(lines, paintRow(label, width, st, g.Ellipsis))
			} else {
				lines = append(lines, st.Render(truncateTo(label, width, g.Ellipsis)))
			}
		}
	}
	total := len(lines)
	curLine := 0
	n := 0
	for si, sec := range v.dateCols {
		n++ // header
		if si == v.dateSec {
			curLine = n + v.dateRow
			break
		}
		n += len(sec.Items)
	}
	off := 0
	if curLine >= height {
		off = curLine - height + 1
	}
	end := min(total, off+height)
	if off > end {
		off = 0
	}
	return strings.Join(lines[off:end], "\n")
}

func (m Model) viewNote(height int) string {
	if m.note == nil {
		return styleMuted.Render("no note — enter on a row")
	}
	backW := 0
	if len(m.note.Backlinks) > 0 {
		backW = min(28, max(16, m.width/5))
	}
	mainW := max(20, m.width-backW)
	header := m.viewNoteHeader(mainW)
	linkBar := m.viewLinkBar(mainW)
	used := lipgloss.Height(header) + lipgloss.Height(linkBar)
	bodyH := max(1, height-used)
	body := windowLines(m.noteBody, m.noteScroll, bodyH, mainW)
	nLines := strings.Count(m.noteBody, "\n") + 1
	body = m.withRightThumb(body, mainW, bodyH, m.noteScroll, nLines)
	main := lipgloss.JoinVertical(lipgloss.Left, header, body, linkBar)
	if backW == 0 {
		return main
	}
	back := m.viewBacklinks(backW, height)
	return lipgloss.JoinHorizontal(lipgloss.Top, main, back)
}

func (m Model) viewNoteHeader(width int) string {
	id := m.note.ObjectID
	heading := m.headingFromDoc(id, m.noteDoc)
	typ := m.objectType(id)
	path := m.note.Path
	if path == "" {
		path = id
	}
	title := heading
	if title == "" {
		title = id
	}
	var topParts []string
	topParts = append(topParts, styleHeader.Render(title))
	if typ != "" {
		topParts = append(topParts, styleDim.Render("["+typ+"]"))
	}
	if path != "" && path != title {
		topParts = append(topParts, styleDim.Render(path))
	} else if id != "" && id != title {
		topParts = append(topParts, styleDim.Render(id))
	}
	top := wrapJoined(topParts, "  ", width)
	skip := m.schemaNameField(typ)
	var pills []string
	for _, k := range m.noteDoc.Order {
		if skip != "" && k == skip {
			continue
		}
		val := m.noteDoc.Fields[k]
		if strings.TrimSpace(val) == "" {
			continue
		}
		pills = append(pills, styleFMKey.Render(k+": ")+styleFMVal.Render(val))
	}
	meta := wrapJoined(pills, styleDim.Render("  "+m.g().Dot+"  "), width)
	if meta == "" {
		return firstLine(top)
	}
	return firstLine(top) + "\n" + firstLine(meta)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func (m Model) viewLinkBar(width int) string {
	if m.note == nil || len(m.note.Links) == 0 {
		return styleDim.Render("links 0")
	}
	link := m.note.Links[m.linkIdx]
	st := styleOk
	switch link.Status {
	case api.LinkUnresolved:
		st = styleLinkBad
	case api.LinkAmbiguous:
		st = styleWarn
	}
	if m.pane == paneMain {
		st = styleLinkSel
	}
	text := link.Text
	if link.SpanOK(m.note.Content) {
		text = m.note.Content[link.ByteStart:link.ByteEnd]
	}
	label := fmt.Sprintf("links %d/%d  %s  %s %s", m.linkIdx+1, len(m.note.Links), text, m.g().Live, link.Status)
	return st.Render(truncateTo(label, width, m.g().Ellipsis))
}

func (m Model) viewBacklinks(width, height int) string {
	focused := m.pane == paneBacklinks
	n := 0
	if m.note != nil {
		n = len(m.note.Backlinks)
	}
	title := "backlinks · " + fmt.Sprintf("%d", n)
	if focused {
		title = m.g().Cursor + " " + title
	}
	previewH := 0
	if m.note != nil && n > 0 && (focused || height >= 14) {
		previewH = height / 2
		if previewH < 6 {
			previewH = min(8, height/3)
		}
		if previewH > height-6 {
			previewH = max(0, height-6)
		}
	}
	innerW := max(1, width-2)
	innerH := max(1, height-2)
	listH := innerH
	if previewH > 0 {
		listH = max(1, innerH-previewH)
	}
	list := m.viewBacklinkList(innerW, listH)
	body := list
	if previewH > 0 {
		prev := m.viewBacklinkPreview(innerW, previewH)
		body = lipgloss.JoinVertical(lipgloss.Left, list, prev)
	}
	return m.frameBox(body, width, height, title, focused, scrollState{})
}

func (m Model) viewBacklinkList(width, height int) string {
	if m.note == nil || len(m.note.Backlinks) == 0 {
		return styleDim.Render("none")
	}
	var b strings.Builder
	inner := max(8, width)
	focused := m.pane == paneBacklinks
	for i, g := range m.note.Backlinks {
		label := m.backlinkLabel(g)
		sel := i == m.backIdx
		line := rowCursorG(m.g(), sel, focused) + truncateTo(label, max(1, inner-2), m.g().Ellipsis)
		st := selectStyle(sel, focused)
		if sel {
			b.WriteString(paintRow(line, inner, st, m.g().Ellipsis))
		} else {
			b.WriteString(st.Render(truncateTo(line, inner, m.g().Ellipsis)))
		}
		b.WriteByte('\n')
		if snip := g.SnippetText(); snip != "" {
			b.WriteString(styleDim.Render(truncateTo("  "+snip, inner, m.g().Ellipsis)))
			b.WriteByte('\n')
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) backlinkLabel(g api.BacklinkGroup) string {
	label := g.DisplayTitle()
	if obj, ok := m.noteIndex[g.Source]; ok && obj.Title != "" && obj.Title != obj.ID {
		label = obj.Title
	}
	if n := g.SourceLine(); n > 0 {
		label += fmt.Sprintf(":%d", n)
	}
	return label
}

func (m Model) viewBacklinkPreview(width, height int) string {
	sep := styleDim.Render(strings.Repeat("─", min(width, 24)))
	if m.note == nil || m.backIdx < 0 || m.backIdx >= len(m.note.Backlinks) {
		return sep
	}
	g := m.note.Backlinks[m.backIdx]
	rd, ok := m.readCache[g.Source]
	var b strings.Builder
	b.WriteString(sep)
	b.WriteByte('\n')
	if !ok || rd == nil {
		b.WriteString(styleMuted.Render("preview…"))
		return b.String()
	}
	doc := frontmatter.Split(rd.Content)
	body := md.Render(doc.Body, max(12, width-1))
	line := backlinkAnchorLine(g, rd.Content, m.note.ObjectID)
	head := m.headingFromDoc(rd.ObjectID, doc)
	if head == "" {
		head = rd.ObjectID
	}
	if line > 0 && rd.Path != "" {
		head = fmt.Sprintf("%s:%d", rd.Path, line)
	} else if rd.Path != "" {
		head = rd.Path
	}
	b.WriteString(styleHeader.Render(truncateTo(head, width, m.g().Ellipsis)))
	b.WriteByte('\n')
	span := mapSourceSpan(rd.Content, body, line, backlinkNeedles(g, m.note.ObjectID)...)
	used := 3
	markStart, markEnd := -1, -1
	if line > 0 && span.ok() {
		markStart, markEnd = span.start, span.end
	}
	b.WriteString(windowLinesSpan(body, span.scroll, max(1, height-used), max(8, width-1), markStart, markEnd))
	return strings.TrimRight(b.String(), "\n")
}

func backlinkNeedles(g api.BacklinkGroup, targetID string) []string {
	out := make([]string, 0, 3+len(g.Lines))
	if s := strings.TrimSpace(g.Snippet); s != "" {
		out = append(out, s)
	}
	if s := strings.TrimSpace(g.Text); s != "" {
		out = append(out, s)
	}
	if s := strings.TrimSpace(g.Context); s != "" {
		out = append(out, s)
	}
	out = append(out, g.Lines...)
	if t := strings.TrimSpace(targetID); t != "" {
		out = append(out, t)
	}
	return out
}

func backlinkAnchorLine(g api.BacklinkGroup, content, targetID string) int {
	if n := g.SourceLine(); n > 0 {
		return n
	}
	needles := make([]string, 0, 2+len(g.Lines))
	if t := strings.TrimSpace(targetID); t != "" {
		needles = append(needles, t)
	}
	needles = append(needles, g.Lines...)
	if content == "" {
		return 0
	}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		for _, n := range needles {
			n = strings.TrimSpace(n)
			if n != "" && strings.Contains(line, n) {
				return i + 1
			}
		}
	}
	return 0
}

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

func (m Model) viewPreview(width, height int) string {
	focused := m.focus == focusPreview
	title := "preview"
	if focused {
		title = m.g().Cursor + " preview"
	}
	innerW := max(1, width-2)
	innerH := max(1, height-2)
	g := m.g()
	var body string
	scroll := scrollState{view: innerH}
	switch {
	case !m.previewOn:
		body = ""
	case m.previewLoading && m.preview == nil:
		body = styleMuted.Render(m.spinGlyph() + " loading")
	case m.preview == nil:
		body = styleDim.Render("no selection — move the cursor")
	default:
		used := 0
		if sel := m.p().selectedObject(); sel != nil && !sel.IsFileObject() {
			if caption := strings.TrimSpace(m.displayTitle(*sel)); caption != "" {
				body = styleHeader.Render(truncateTo(caption, innerW, g.Ellipsis)) + "\n"
				used++
			}
		}
		head := m.headingFromDoc(m.preview.ObjectID, m.previewDoc)
		if head == "" {
			head = m.preview.ObjectID
		}
		body += styleHeader.Render(truncateTo(head, innerW, g.Ellipsis)) + "\n"
		used++
		loc := m.preview.Path
		if m.previewLine > 0 {
			if loc == "" {
				loc = m.preview.ObjectID
			}
			loc = fmt.Sprintf("%s:%d", loc, m.previewLine)
		}
		if loc != "" {
			st := styleDim
			if m.previewLine > 0 {
				st = styleHeader
			}
			body += st.Render(truncateTo(loc, innerW, g.Ellipsis)) + "\n"
			used++
		}
		rendered := m.previewRendered(innerW)
		markStart, markEnd := -1, -1
		if m.previewLine > 0 || len(m.anchorNeedles()) > 0 {
			span := mapSourceSpan(m.preview.Content, rendered, m.previewLine, m.anchorNeedles()...)
			if span.ok() {
				markStart, markEnd = span.start, span.end
			}
		}
		winH := max(1, innerH-used)
		off := m.previewScroll
		if m.previewWidth != innerW {
			nLines := strings.Count(rendered, "\n") + 1
			off = mapSourceSpan(m.preview.Content, rendered, m.previewLine, m.anchorNeedles()...).scrollInView(winH, nLines)
		}
		body += windowLinesSpan(rendered, off, winH, innerW, markStart, markEnd)
		nLines := strings.Count(rendered, "\n") + 1
		scroll = scrollState{offset: off, total: nLines, view: winH}
	}
	return m.frameBox(body, width, height, title, focused, scroll)
}

func (m Model) previewRendered(innerW int) string {
	if m.preview == nil {
		return m.previewBody
	}
	if innerW < 1 {
		innerW = 1
	}
	if m.previewWidth == innerW && m.previewBody != "" {
		return m.previewBody
	}
	return md.Render(m.previewDoc.Body, innerW)
}

func (m Model) objectType(id string) string {
	if obj, ok := m.noteIndex[id]; ok && obj.Type != "" {
		return obj.Type
	}
	return m.p().typeName
}

func (m Model) schemaNameField(typeName string) string {
	if typeName != "" {
		if ts, ok := m.schema.Types[typeName]; ok {
			return ts.NameField
		}
	}
	if tn := m.p().typeName; tn != "" {
		return m.schema.Types[tn].NameField
	}
	return ""
}

func (m Model) headingFromDoc(id string, doc frontmatter.Doc) string {
	if nf := m.schemaNameField(m.objectType(id)); nf != "" {
		if name := doc.Fields[nf]; name != "" {
			return name
		}
	}
	if obj, ok := m.noteIndex[id]; ok && obj.Title != "" {
		return obj.Title
	}
	if id != "" {
		return id
	}
	return ""
}

func (m Model) displayTitle(obj api.Object) string {
	if !obj.IsTrait() || obj.HasTraitContent() {
		return obj.Title
	}
	if parent, ok := m.noteIndex[obj.OpenRef()]; ok {
		if t := strings.TrimSpace(parent.Title); t != "" && t != parent.ID {
			return t
		}
	}
	return obj.Title
}

func (m Model) labeled(obj api.Object) api.Object {
	if t := m.displayTitle(obj); t != obj.Title {
		obj.Title = t
	}
	return obj
}

func listColumns(objects []api.Object, fields, hide []string, ts api.TypeSchema) ([]string, int) {
	var cols []string
	flex := 0
	switch {
	case len(fields) > 0:
		cols = append([]string{}, fields...)
		flex = flexColumnIndex(cols)
	case traitRows(objects):
		cols = append([]string{}, api.TraitListColumns...)
		flex = flexColumnIndex(cols)
	default:
		extras := defaultFields(ts)
		if !objectRowsNeedLabel(objects) {
			cols = append([]string{api.ColID}, extras...)
			flex = -1
		} else {
			cols = append(cols, api.ColTitle, api.ColID)
			skip := ts.NameField
			for _, f := range extras {
				if skip != "" && f == skip {
					continue
				}
				cols = append(cols, f)
			}
			flex = 0
		}
	}
	cols = api.ApplyHide(cols, hide)
	if flex >= len(cols) {
		flex = flexColumnIndex(cols)
	}
	return cols, flex
}

func objectRowsNeedLabel(objects []api.Object) bool {
	n := min(len(objects), 24)
	for i := 0; i < n; i++ {
		t := strings.TrimSpace(objects[i].Title)
		if t != "" && t != objects[i].ID {
			return true
		}
	}
	return false
}

const listGutterW = 3

func columnHeading(c string) string {
	return c
}

func trimListColumns(cols []string, flex, innerW int) ([]string, int) {
	if len(cols) <= 1 {
		if flex < 0 || flex >= len(cols) {
			flex = 0
		}
		return cols, flex
	}
	var keepExtra int
	switch {
	case innerW < 36:
		keepExtra = 0
	case innerW < 48:
		keepExtra = 1
	case innerW < 56:
		keepExtra = 2
	default:
		return cols, flex
	}
	if keepExtra >= len(cols)-1 {
		return cols, flex
	}
	fi := flex
	if fi < 0 || fi >= len(cols) {
		fi = 0
	}
	out := make([]string, 0, 1+keepExtra)
	out = append(out, cols[fi])
	extras := make([]string, 0, keepExtra)
	for i := len(cols) - 1; i >= 0 && len(extras) < keepExtra; i-- {
		if i == fi {
			continue
		}
		extras = append(extras, cols[i])
	}
	for l, r := 0, len(extras)-1; l < r; l, r = l+1, r-1 {
		extras[l], extras[r] = extras[r], extras[l]
	}
	out = append(out, extras...)
	return out, 0
}

func traitRows(objects []api.Object) bool {
	return len(objects) > 0 && objects[0].IsTrait()
}

func flexColumnIndex(cols []string) int {
	for i, c := range cols {
		switch api.CanonicalColumn(c) {
		case api.ColTitle:
			return i
		}
	}
	if len(cols) == 0 {
		return -1
	}
	return 0
}

func rowCells(obj api.Object, cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = rowCell(obj, c)
	}
	return out
}

func rowCell(obj api.Object, col string) string {
	if col == "" {
		return ""
	}
	switch api.CanonicalColumn(col) {
	case api.ColTitle:
		if obj.Title != "" {
			return obj.Title
		}
		return obj.ID
	case api.ColID:
		return obj.ID
	case api.ColType:
		return obj.Type
	case api.ColTrait:
		if s := api.ScalarString(obj.Fields["trait_type"]); s != "" {
			return s
		}
		return api.ScalarString(obj.Fields[col])
	case api.ColValue:
		if s := api.ScalarString(obj.Fields["value"]); s != "" {
			return s
		}
		return api.ScalarString(obj.Fields[col])
	case api.ColPath:
		return obj.FilePath
	case api.ColLine:
		if obj.Line > 0 {
			return strconv.Itoa(obj.Line)
		}
		return ""
	case api.ColSource:
		return api.TraitSource(obj)
	default:
		return api.ScalarString(obj.Fields[col])
	}
}

func formatRow(cells []string, widths []int) string {
	return formatRowFlex(cells, widths, -1, false)
}

func formatRowFlex(cells []string, widths []int, flex int, dim bool) string {
	parts := make([]string, len(cells))
	for i, c := range cells {
		w := 8
		if i < len(widths) {
			w = widths[i]
		}
		text := truncate(c, w)
		styled := text
		if dim && flex >= 0 && i != flex && text != "" {
			styled = styleDim.Render(text)
		}
		pad := w - lipgloss.Width(text)
		if pad > 0 {
			styled += strings.Repeat(" ", pad)
		}
		parts[i] = styled
	}
	return strings.Join(parts, "  ")
}

func columnWidths(objects []api.Object, cols []string, total, flex int) []int {
	n := len(cols)
	if n == 0 {
		return nil
	}
	w := make([]int, n)
	for i, c := range cols {
		w[i] = min(24, max(len(c), 4))
	}
	limit := min(len(objects), 40)
	for i := 0; i < limit; i++ {
		cells := rowCells(objects[i], cols)
		for j, cell := range cells {
			if j == flex {
				continue
			}
			if l := lipgloss.Width(cell); l > w[j] {
				w[j] = min(columnCap(cols[j]), l)
			}
		}
	}
	gaps := 2 * (n - 1)
	if flex >= 0 && flex < n {
		others := 0
		for i, x := range w {
			if i != flex {
				others += x
			}
		}
		remain := total - gaps - others
		const minFlex = 12
		if total > 0 && remain < minFlex {
			avail := max(0, total-gaps-minFlex)
			if others > 0 && avail < others {
				scale := float64(avail) / float64(others)
				for i := range w {
					if i == flex {
						continue
					}
					w[i] = max(4, int(float64(w[i])*scale))
				}
			}
			others = 0
			for i, x := range w {
				if i != flex {
					others += x
				}
			}
			remain = total - gaps - others
		}
		if total <= 0 {
			w[flex] = minFlex
		} else {
			w[flex] = max(4, remain)
		}
		return w
	}
	sum := 0
	for _, x := range w {
		sum += x
	}
	sum += gaps
	if sum > total && total > 0 {
		scale := float64(total-gaps) / float64(sum-gaps)
		for i := range w {
			w[i] = max(4, int(float64(w[i])*scale))
		}
	}
	return w
}

func columnCap(col string) int {
	switch api.CanonicalColumn(col) {
	case api.ColTrait, api.ColValue, api.ColLine:
		return 14
	case api.ColSource, api.ColPath:
		return 22
	default:
		return 36
	}
}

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
