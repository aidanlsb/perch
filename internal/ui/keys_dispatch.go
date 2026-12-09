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
	case overlayHelp:
		return m.keysHelp(msg)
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
	if m.pending == "space" {
		return m.keysLeader(msg)
	}
	if key == "q" {
		return m, tea.Quit
	}
	if key == "e" {
		return m.openEditor()
	}
	if key == "?" {
		m.overlay = overlayHelp
		m.helpOff = 0
		return m, nil
	}
	if isSlash(msg) {
		if m.screen == kindHome {
			return m.openSearchPicker()
		}
		return m.startSearch()
	}
	if m.screen == kindHome {
		return m.keysHome(msg)
	}
	if m.screen == kindNote {
		return m.keysNote(msg)
	}
	return m.keysBrowse(msg)
}

func (m Model) keysHelp(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "?", "esc", "q":
		m.overlay = overlayNone
		return m, nil
	case "j", "down":
		m.helpOff++
	case "k", "up":
		if m.helpOff > 0 {
			m.helpOff--
		}
	case "ctrl+d":
		m.helpOff += m.pageSize()
	case "ctrl+u":
		m.helpOff = max(0, m.helpOff-m.pageSize())
	case "g":
		m.helpOff = 0
	case "G":
		m.helpOff = 1 << 20
	}
	return m, nil
}

func (m Model) startLeader() (Model, tea.Cmd) {
	m.pending = "space"
	return m, nil
}

func (m Model) keysLeader(msg tea.KeyMsg) (Model, tea.Cmd) {
	m.pending = ""
	if isSlash(msg) {
		return m.startSearch()
	}
	if isSpace(msg) {
		return m.openNavPicker()
	}
	key := keyIdent(msg)
	switch key {
	case "h":
		return m.goHome()
	case "t":
		return m.openTypePicker()
	case "d":
		return m.openDatePicker()
	case "q":
		return m.openQueryPicker()
	case "v", "l":
		return m.openViewsPicker()
	case "f":
		return m.openNotesPicker()
	case "s":
		return m.openSearchPicker()
	case "a":
		return m.openActionsPicker()
	case "n":
		return m.openNewLeader()
	case "S":
		return m.openSchemaLeader()
	case ",":
		return m.openConfigAtView()
	case "esc":
		return m, nil
	}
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
		m.jumpSearchFirst()
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	if text := typedText(msg); text != "" {
		m.searchQ += text
		m.jumpSearchFirst()
	}
	return m, nil
}
