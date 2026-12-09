package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/aidanlsb/perch/internal/md"
	"github.com/charmbracelet/lipgloss"
)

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
