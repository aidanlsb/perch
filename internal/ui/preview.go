package ui

import (
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/aidanlsb/perch/internal/md"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) onPreviewRead(msg readMsg) (Model, tea.Cmd) {
	if msg.purpose == "backlink" {
		if msg.result != nil && m.readCache != nil {
			m.readCache[msg.result.ObjectID] = msg.result
		}
		return m, nil
	}
	if msg.id != "" && msg.id != m.previewID {
		return m, nil
	}
	m.previewLoading = false
	if msg.err != nil {
		if msg.live {
			m.liveErr = liveErrRefresh
			return m, nil
		}
		m.preview = nil
		m.previewBody = styleErr.Render(msg.err.Error())
		return m, nil
	}
	if msg.result != nil {
		if m.readCache != nil {
			m.readCache[msg.result.ObjectID] = msg.result
		}
		scroll := m.previewScroll
		m.setPreview(msg.result)
		if msg.keep {
			m.previewScroll = scroll
		}
		if msg.vault != "" {
			m.vaultPath = msg.vault
		}
		if msg.live {
			m.liveErr = ""
		}
	}
	return m, nil
}

func (m *Model) setPreview(rd *api.ReadResult) {
	m.preview = rd
	m.previewDoc = frontmatter.Split(rd.Content)
	w := m.previewRenderWidth()
	m.previewWidth = w
	m.previewBody = md.Render(m.previewDoc.Body, w)
	m.applyPreviewScroll()
}

func (m Model) previewRenderWidth() int {
	pw := m.previewPaneWidth()
	if pw <= 0 {
		if m.zoomed && m.zoomTarget() == focusPreview {
			pw = max(1, m.width)
		} else {
			pw = max(previewMinW, m.width*2/5)
		}
	}
	return max(20, pw-2)
}

func (m *Model) applyPreviewScroll() {
	if m.preview == nil {
		m.previewScroll = 0
		return
	}
	span := mapSourceSpan(m.preview.Content, m.previewBody, m.previewLine, m.anchorNeedles()...)
	n := strings.Count(m.previewBody, "\n") + 1
	m.previewScroll = span.scrollInView(m.previewBodyHeight(), n)
}

func (m Model) previewBodyHeight() int {
	h := m.height - 4
	h -= 3
	return max(1, h)
}

func (m *Model) rerenderMarkdown() {
	if m.note != nil {
		m.noteBody = md.Render(m.noteDoc.Body, m.noteBodyWidth())
	}
	if m.preview == nil {
		return
	}
	w := m.previewRenderWidth()
	if w != m.previewWidth || m.previewBody == "" {
		m.previewWidth = w
		m.previewBody = md.Render(m.previewDoc.Body, w)
	}
	m.applyPreviewScroll()
}

func (m Model) togglePreview() (Model, tea.Cmd) {
	m.previewOn = !m.previewOn
	if p := m.focusedView(); p != nil {
		p.previewOff = !m.previewOn
	}
	if !m.previewOn {
		if m.focus == focusPreview {
			m.focusMainArea()
		}
		return m, nil
	}
	return m.previewCmd()
}

func (m Model) previewCmd() (Model, tea.Cmd) {
	if !m.previewOn || m.screen == kindNote || m.screen == kindHome {
		return m, nil
	}
	obj := m.selectedObject()
	if obj == nil {
		m.preview = nil
		m.previewID = ""
		m.previewLine = 0
		m.previewBody = ""
		return m, nil
	}
	ref := obj.OpenRef()
	if ref == "" {
		m.preview = nil
		m.previewID = ""
		m.previewLine = 0
		m.previewBody = ""
		return m, nil
	}
	same := m.previewID == ref && m.preview != nil
	m.previewLine = obj.Line
	m.scrollNeedle = objectNeedle(*obj)
	if same {
		m.applyPreviewScroll()
		return m, nil
	}
	m.previewID = ref
	if rd, ok := m.readCache[ref]; ok {
		m.setPreview(rd)
		return m, nil
	}
	m.previewLoading = true
	return m, fetchRead(m.client, m.gen, ref, "preview")
}
