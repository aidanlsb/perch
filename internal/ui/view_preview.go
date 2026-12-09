package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/aidanlsb/perch/internal/md"
)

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
