package ui

import (
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) keysNote(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if m.pending == "g" {
		m.pending = ""
		if key == "g" {
			m.noteScroll = 0
			return m, nil
		}
		if key == "h" {
			return m.goHome()
		}
	}
	if m.pending == "[" {
		m.pending = ""
		if key == "d" {
			return m.openDailyShift(-1)
		}
		return m.historyGo(-1)
	}
	if m.pending == "]" {
		m.pending = ""
		if key == "d" {
			return m.openDailyShift(1)
		}
		return m.historyGo(1)
	}
	if isSlash(msg) {
		return m.startSearch()
	}
	if isSpace(msg) {
		return m.startLeader()
	}
	switch key {
	case ",":
		return m.openConfigAtView()
	case "s":
		return m.startSet()
	case "esc":
		if m.pane == paneBacklinks {
			m.pane = paneMain
			return m, nil
		}
		return m.historyGo(-1)
	case "backspace", "ctrl+o":
		return m.historyGo(-1)
	case "ctrl+i":
		return m.historyGo(1)
	case "ctrl+p":
		return m.openNotesPicker()
	case "r":
		if m.note != nil {
			gen := m.nextGen()
			m.loading = true
			return m, fetchRead(m.client, gen, m.note.ObjectID, "note")
		}
		return m, nil
	case "tab":
		m.cycleLink(1)
		return m, nil
	case "shift+tab":
		m.cycleLink(-1)
		return m, nil
	case "h", "left":
		m.pane = paneMain
		return m, nil
	case "l", "right":
		m.pane = paneBacklinks
		return m, nil
	case "[":
		if isDailyNoteID(m.noteID()) {
			m.pending = "["
			return m, nil
		}
		return m.historyGo(-1)
	case "]":
		if isDailyNoteID(m.noteID()) {
			m.pending = "]"
			return m, nil
		}
		return m.historyGo(1)
	case "enter":
		return m.followOrOpenBacklink()
	case "j", "down":
		if m.pane == paneBacklinks {
			return m.keysNoteMoveBack(1)
		}
		m.noteScroll++
		return m, nil
	case "k", "up":
		if m.pane == paneBacklinks {
			return m.keysNoteMoveBack(-1)
		}
		if m.noteScroll > 0 {
			m.noteScroll--
		}
		return m, nil
	case "g":
		m.pending = "g"
		return m, nil
	case "G":
		m.noteScroll = 1 << 20
		return m, nil
	case "ctrl+d":
		m.noteScroll += m.pageSize()
		return m, nil
	case "ctrl+u":
		m.noteScroll = max(0, m.noteScroll-m.pageSize())
		return m, nil
	}
	return m, nil
}

func (m *Model) moveBack(delta int) {
	if m.note == nil {
		return
	}
	m.backIdx = clamp(m.backIdx+delta, 0, max(0, len(m.note.Backlinks)-1))
}

func (m Model) keysNoteMoveBack(delta int) (Model, tea.Cmd) {
	m.moveBack(delta)
	return m, m.backlinkPreviewCmd()
}

func (m Model) backlinkPreviewCmd() tea.Cmd {
	if m.note == nil || m.backIdx < 0 || m.backIdx >= len(m.note.Backlinks) {
		return nil
	}
	src := strings.TrimSpace(m.note.Backlinks[m.backIdx].Source)
	if src == "" {
		return nil
	}
	if _, ok := m.readCache[src]; ok {
		return nil
	}
	return fetchRead(m.client, m.gen, src, "backlink")
}

func (m *Model) cycleLink(delta int) {
	if m.note == nil || len(m.note.Links) == 0 {
		return
	}
	n := len(m.note.Links)
	m.linkIdx = (m.linkIdx + delta + n) % n
}

func (m Model) openSelectedNote() (Model, tea.Cmd) {
	obj := m.selectedObject()
	if obj == nil {
		return m, nil
	}
	id := obj.OpenRef()
	if id == "" {
		return m, nil
	}
	m.scrollNeedle = objectNeedle(*obj)
	return m.openNoteAt(id, obj.Line)
}

func (m Model) openNote(id string) (Model, tea.Cmd) {
	return m.openNoteAt(id, 0)
}

func (m Model) openNoteAt(id string, line int) (Model, tea.Cmd) {
	if id == "" {
		return m, nil
	}
	if m.screen == kindNote && m.histPtr >= 0 && m.histPtr < len(m.hist) && m.hist[m.histPtr].NoteID == id {
		if line > 0 {
			m.setCurrentNoteLine(line)
			return m.fetchNote(id)
		}
		return m, nil
	}
	m.beginNav()
	m.overlay = overlayNone
	fr := histFrame{Screen: kindNote, NoteID: id, Line: line}
	if m.histPtr < 0 || len(m.hist) == 0 {
		m.hist = []histFrame{fr}
		m.histPtr = 0
	} else {
		m.hist = append(m.hist, fr)
		m.histPtr = len(m.hist) - 1
	}
	return m.fetchNote(id)
}

func (m Model) fetchNote(id string) (Model, tea.Cmd) {
	gen := m.nextGen()
	m.loading = true
	m.status = "reading " + id + "…"
	m.overlay = overlayNone
	return m, fetchRead(m.client, gen, id, "note")
}

func (m *Model) restoreNoteFrame(rd *api.ReadResult) bool {
	if m.histPtr < 0 || m.histPtr >= len(m.hist) {
		return false
	}
	fr := m.hist[m.histPtr]
	if fr.Screen != kindNote || !fr.HasView {
		return false
	}
	nLinks, nBack := 0, 0
	if rd != nil {
		nLinks = len(rd.Links)
		nBack = len(rd.Backlinks)
	}
	m.noteScroll = max(0, fr.Scroll)
	m.pane = fr.Pane
	if m.pane == paneBacklinks && nBack == 0 {
		m.pane = paneMain
	}
	m.linkIdx = clamp(fr.LinkIdx, 0, max(0, nLinks-1))
	m.backIdx = clamp(fr.BackIdx, 0, max(0, nBack-1))
	return true
}

func (m Model) followOrOpenBacklink() (Model, tea.Cmd) {
	if m.note == nil {
		return m, nil
	}
	if m.pane == paneBacklinks {
		if m.backIdx >= 0 && m.backIdx < len(m.note.Backlinks) {
			g := m.note.Backlinks[m.backIdx]
			content := ""
			if rd, ok := m.readCache[g.Source]; ok && rd != nil {
				content = rd.Content
			}
			m.scrollNeedle = firstNonEmpty(backlinkNeedles(g, m.note.ObjectID)...)
			return m.openNoteAt(g.Source, backlinkAnchorLine(g, content, m.note.ObjectID))
		}
		return m, nil
	}
	if len(m.note.Links) == 0 {
		return m, nil
	}
	link := m.note.Links[m.linkIdx]
	if tgt := link.FollowTarget(); tgt != "" {
		return m.openNote(tgt)
	}
	if link.Status == api.LinkAmbiguous {
		m.errMsg = "ambiguous: " + strings.Join(link.Matches, ", ")
		return m, nil
	}
	m.errMsg = "unresolved: " + link.Target
	return m, nil
}

func (m Model) noteBodyWidth() int {
	w := m.width - 4
	if m.note != nil && len(m.note.Backlinks) > 0 {
		w -= 22
	}
	if w < 24 {
		w = 24
	}
	return w
}

func (m Model) noteID() string {
	if m.note == nil {
		return ""
	}
	return m.note.ObjectID
}
