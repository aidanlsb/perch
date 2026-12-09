package ui

import (
	"github.com/aidanlsb/perch/internal/layout"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) keysBrowse(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if m.pending == "ctrlw" {
		return m.keysCtrlW(msg)
	}
	if m.pending == "g" {
		m.pending = ""
		if key == "g" {
			m.moveToStart()
			return m.afterMove()
		}
		if key == "h" {
			return m.goHome()
		}
	}
	if isSlash(msg) {
		return m.startSearch()
	}
	if isSpace(msg) {
		return m.startLeader()
	}
	if m2, cmd, ok := m.keysSelect(key); ok {
		return m2, cmd
	}
	if act, ok := m.actionByKey(key); ok {
		return m.runViewAction(act)
	}
	switch key {
	case "esc":
		return m.browseUnwind("esc")
	case "backspace":
		return m.browseUnwind("backspace")
	case "[", "ctrl+o":
		return m.historyGo(-1)
	case "]", "ctrl+i":
		return m.historyGo(1)
	case "ctrl+p":
		return m.openNotesPicker()
	case ",":
		return m.openConfigAtView()
	case "S":
		return m.startSaveView()
	case "s":
		return m.startSet()
	case "x":
		return m.keysTraitFast()
	case "H":
		return m.moveBoardCard(-1)
	case "L":
		return m.moveBoardCard(1)
	case "n":
		m.jumpSearch(1)
		return m.afterMove()
	case "N":
		m.jumpSearch(-1)
		return m.afterMove()
	case ".":
		return m.cycleGroup()
	case "p":
		return m.togglePreview()
	case ":":
		m.overlay = overlayRQL
		m.rql = ""
		return m, nil
	case "r":
		return m.refresh()
	case "enter":
		return m.enterBrowse()
	case "tab":
		return m.cycleFocus(1), nil
	case "shift+tab":
		return m.cycleFocus(-1), nil
	case "ctrl+w":
		m.pending = "ctrlw"
		return m, nil
	case "ctrl+h":
		return m.moveFocus(-1, 0), nil
	case "ctrl+j":
		return m.moveFocus(0, 1), nil
	case "ctrl+k":
		return m.moveFocus(0, -1), nil
	case "ctrl+l":
		return m.moveFocus(1, 0), nil
	case "j", "down":
		if m.focus == focusPreview {
			m.previewScroll++
			return m, nil
		}
		m.move(1)
		return m.afterMove()
	case "k", "up":
		if m.focus == focusPreview {
			if m.previewScroll > 0 {
				m.previewScroll--
			}
			return m, nil
		}
		m.move(-1)
		return m.afterMove()
	case "g":
		m.pending = "g"
		return m, nil
	case "G":
		if m.focus == focusPreview {
			m.previewScroll = 1 << 20
			return m, nil
		}
		m.moveToEnd()
		return m.afterMove()
	case "ctrl+d":
		m.move(m.pageSize())
		return m.afterMove()
	case "ctrl+u":
		m.move(-m.pageSize())
		return m.afterMove()
	case "h", "left":
		return m.keyH()
	case "l", "right":
		return m.keyL()
	}
	return m, nil
}

func (m Model) browseUnwind(key string) (Model, tea.Cmd) {
	if key == "esc" {
		if p := m.focusedView(); p != nil && p.hasMarks() {
			p.clearMarks()
			return m, nil
		}
	}
	if key == "esc" && m.searchQ != "" {
		m.searchQ = ""
		m.searchHits = nil
		m.applyFilterAndGroup()
		return m, nil
	}
	if m.focus == focusPreview {
		m.focusMainArea()
		return m, nil
	}
	if m.zoomed {
		m.zoomed = false
		return m, nil
	}
	if p := m.focusedView(); p != nil && p.bind != "" {
		if d := m.viewByID(p.bind); d != nil {
			m.setFocus(d.id)
			return m, nil
		}
	}
	return m.historyGo(-1)
}

func (m Model) enterBrowse() (Model, tea.Cmd) {
	if tgt := m.boundTarget(m.focus); tgt != "" {
		m.setFocus(tgt)
		return m, nil
	}
	return m.openSelectedNote()
}

func (m Model) keyH() (Model, tea.Cmd) {
	if m.focus == focusPreview {
		if len(m.panes) > 0 {
			m.setFocus(m.panes[len(m.panes)-1].id)
		}
		return m, nil
	}
	p := m.p()
	if p.spec.Kind == kindBoard {
		p.moveBoardCol(-1)
		return m.afterMove()
	}
	return m, nil
}

func (m Model) keyL() (Model, tea.Cmd) {
	p := m.focusedView()
	if p != nil && p.spec.Kind == kindBoard && m.focus == p.id {
		p.moveBoardCol(1)
		return m.afterMove()
	}
	if m.previewOn {
		m.setFocus(focusPreview)
	}
	return m, nil
}

func (m Model) afterMove() (Model, tea.Cmd) {
	var c tea.Cmd
	m, c = m.previewCmd()
	cmds := []tea.Cmd{c}
	if p := m.focusedView(); p != nil {
		var bound tea.Cmd
		m, bound = m.refreshBound(p.id)
		cmds = append(cmds, bound)
	}
	return m, batchCmds(cmds)
}

func (m Model) startSearch() (Model, tea.Cmd) {
	m.pending = ""
	if m.screen == kindNote {
		var cmd tea.Cmd
		m, cmd = m.historyGo(-1)
		m.overlay = overlaySearch
		return m, cmd
	}
	m.overlay = overlaySearch
	return m, nil
}

func (m Model) cycleGroup() (Model, tea.Cmd) {
	p := m.p()
	if p.spec.Kind != layout.KindDate {
		m.status = p.spec.DisplayName()
		return m, nil
	}
	next := layout.NextGranularity(p.spec)
	p.applySpec(next, m.typeSchemaFor(p))
	m.status = next.DisplayName() + " / " + next.Granularity
	return m.previewCmd()
}

func (m *Model) move(delta int) {
	if p := m.focusedView(); p != nil {
		p.move(delta)
	}
}

func (m *Model) moveToStart() {
	if m.focus == focusPreview {
		m.previewScroll = 0
		return
	}
	if p := m.focusedView(); p != nil {
		p.moveToStart()
	}
}

func (m *Model) moveToEnd() {
	if p := m.focusedView(); p != nil {
		p.moveToEnd()
	}
}
