package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) onKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.overlay {
	case overlaySearch:
		return m.keysSearch(msg)
	case overlayPicker:
		return m.keysPicker(msg)
	case overlayDate:
		return m.keysDate(msg)
	case overlayRQL:
		return m.keysRQL(msg)
	case overlayArgs:
		return m.keysArgs(msg)
	case overlaySave:
		return m.keysSave(msg)
	case overlayPrompt:
		return m.keysPrompt(msg)
	case overlayConfirm:
		return m.keysConfirm(msg)
	case overlayWhich:
		return m.keysWhich(msg)
	case overlayForm:
		return m.keysForm(msg)
	}
	if m.created.id != "" {
		switch key {
		case "enter":
			id := m.created.id
			m.created = createdToast{}
			return m.openNote(id)
		case "e":
			id := m.created.id
			path := m.created.path
			m.created = createdToast{}
			return m.openEditorPath(path, id, 0)
		default:
			m.created = createdToast{}
		}
	}
	if m.overlay == overlayNone && m.pending == "" && m.screen == kindBrowse {
		if m2, cmd, ok := m.keysSelect(key); ok {
			return m2, cmd
		}
		if act, ok := m.actionByKey(key); ok {
			return m.runViewAction(act)
		}
	}
	if m2, cmd, ok := m.dispatchKey(msg); ok {
		return m2, cmd
	}
	return m, nil
}

func (m Model) startLeader() (Model, tea.Cmd) {
	m.pending = "space"
	return m, nil
}

func (m Model) keysTraitFast() (Model, tea.Cmd) {
	objs := m.actionObjects()
	if len(objs) == 0 {
		m.status = "not a trait"
		return m, nil
	}
	if !allTraits(objs) {
		m.status = "not a trait"
		return m, nil
	}
	return m.startTraitFast(objs[0])
}

func (m Model) keysRQL(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc":
		m.rql = ""
		return m.dismissOverlay()
	case "enter":
		q := strings.TrimSpace(m.rql)
		m.overlay = overlayNone
		if q == "" {
			return m, nil
		}
		return m.loadRQL(q)
	case "backspace":
		m.rql = dropLastRune(m.rql)
		return m, nil
	}
	if text := typedText(msg); text != "" {
		m.rql += text
	}
	return m, nil
}

func (m Model) keysSearch(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc":
		m.searchQ = ""
		m.searchHits = nil
		m.overlay = overlayNone
		m.applyFilterAndGroup()
		return m, nil
	case "enter":
		m.overlay = overlayNone
		m.jumpSearchFirst()
		return m, nil
	case "backspace":
		m.searchQ = dropLastRune(m.searchQ)
		m.applyFilterAndGroup()
		m.jumpSearchFirst()
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	if text := typedText(msg); text != "" {
		m.searchQ += text
		m.applyFilterAndGroup()
		m.jumpSearchFirst()
	}
	return m, nil
}
