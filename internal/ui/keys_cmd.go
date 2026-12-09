package ui

import tea "github.com/charmbracelet/bubbletea"

// keyCmd is one action the binding table can dispatch.
type keyCmd int

const (
	cmdNone keyCmd = iota

	cmdQuitAlways
	cmdQuit
	cmdHelp
	cmdEditor
	cmdConfig
	cmdSaveView

	cmdLeader
	cmdHome
	cmdTypePicker
	cmdDailyPicker
	cmdQueryPicker
	cmdViewsPicker
	cmdNotesPicker
	cmdSearchPicker
	cmdActionsPicker
	cmdNewLeader
	cmdSchemaLeader
	cmdNavPicker
	cmdLeaderCancel
	cmdStartSearch

	cmdHelpClose
	cmdHelpDown
	cmdHelpUp
	cmdHelpPageDown
	cmdHelpPageUp
	cmdHelpTop
	cmdHelpBottom

	cmdMove
	cmdPendingG
	cmdMoveStart
	cmdMoveEnd
	cmdPageDown
	cmdPageUp
	cmdEnter
	cmdSelectToggle
	cmdSelectRange
	cmdSelectAll
	cmdSet
	cmdTraitFast
	cmdRestoreLast
	cmdBoardLeft
	cmdBoardRight
	cmdUnwind
	cmdHistoryBack
	cmdHistoryForward
	cmdSearchNext
	cmdSearchPrev
	cmdCycleGran
	cmdLoadMore
	cmdTogglePreview
	cmdRQL
	cmdRefresh
	cmdFocusNext
	cmdFocusPrev
	cmdPendingCtrlW
	cmdFocusLeft
	cmdFocusDown
	cmdFocusUp
	cmdFocusRight
	cmdCtrlWZoom
	cmdCtrlWRestore

	cmdHomeSecNext
	cmdHomeSecPrev
	cmdHomeEnd
	cmdDailyToday

	cmdNoteLinkNext
	cmdNoteLinkPrev
	cmdNoteEnter
	cmdNoteBack
	cmdPendingOpenBracket
	cmdPendingCloseBracket
	cmdDailyPrev
	cmdDailyNext
)

func (m Model) execCmd(cmd keyCmd, msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch cmd {
	case cmdQuitAlways, cmdQuit:
		return m, tea.Quit
	case cmdHelp:
		m.overlay = overlayHelp
		m.helpOff = 0
		return m, nil
	case cmdEditor:
		return m.openEditor()
	case cmdConfig:
		return m.openConfigAtView()
	case cmdSaveView:
		return m.startSaveView()

	case cmdLeader:
		return m.startLeader()
	case cmdHome:
		return m.goHome()
	case cmdTypePicker:
		return m.openTypePicker()
	case cmdDailyPicker:
		return m.openDatePicker()
	case cmdQueryPicker:
		return m.openQueryPicker()
	case cmdViewsPicker:
		return m.openViewsPicker()
	case cmdNotesPicker:
		return m.openNotesPicker()
	case cmdSearchPicker:
		return m.openSearchPicker()
	case cmdActionsPicker:
		return m.openActionsPicker()
	case cmdNewLeader:
		return m.openNewLeader()
	case cmdSchemaLeader:
		return m.openSchemaLeader()
	case cmdNavPicker:
		return m.openNavPicker()
	case cmdLeaderCancel:
		return m, nil
	case cmdStartSearch:
		if m.screen == kindHome {
			return m.openSearchPicker()
		}
		return m.startSearch()

	case cmdHelpClose:
		m.overlay = overlayNone
		return m, nil
	case cmdHelpDown:
		m.helpOff++
		return m, nil
	case cmdHelpUp:
		if m.helpOff > 0 {
			m.helpOff--
		}
		return m, nil
	case cmdHelpPageDown:
		m.helpOff += m.pageSize()
		return m, nil
	case cmdHelpPageUp:
		m.helpOff = max(0, m.helpOff-m.pageSize())
		return m, nil
	case cmdHelpTop:
		m.helpOff = 0
		return m, nil
	case cmdHelpBottom:
		m.helpOff = 1 << 20
		return m, nil

	case cmdMove:
		return m.execMove(key)
	case cmdPendingG:
		m.pending = "g"
		return m, nil
	case cmdMoveStart:
		return m.execMoveStart()
	case cmdMoveEnd:
		return m.execMoveEnd()
	case cmdPageDown:
		return m.execPage(1)
	case cmdPageUp:
		return m.execPage(-1)
	case cmdEnter:
		return m.execEnter()
	case cmdSelectToggle, cmdSelectRange, cmdSelectAll:
		if m2, c, ok := m.keysSelect(key); ok {
			return m2, c
		}
		return m, nil
	case cmdSet:
		return m.startSet()
	case cmdTraitFast:
		return m.keysTraitFast()
	case cmdRestoreLast:
		return m.restoreLastTrash()
	case cmdBoardLeft:
		return m.moveBoardCard(-1)
	case cmdBoardRight:
		return m.moveBoardCard(1)
	case cmdUnwind:
		return m.browseUnwind(key)
	case cmdHistoryBack:
		return m.historyGo(-1)
	case cmdHistoryForward:
		return m.historyGo(1)
	case cmdSearchNext:
		m.jumpSearch(1)
		return m.afterMove()
	case cmdSearchPrev:
		m.jumpSearch(-1)
		return m.afterMove()
	case cmdCycleGran:
		return m.cycleGroup()
	case cmdLoadMore:
		return m.loadMore()
	case cmdTogglePreview:
		return m.togglePreview()
	case cmdRQL:
		m.overlay = overlayRQL
		m.rql = ""
		return m, nil
	case cmdRefresh:
		if m.screen == kindNote && m.note != nil {
			gen := m.nextGen()
			m.loading = true
			return m, fetchRead(m.client, gen, m.note.ObjectID, "note")
		}
		return m.refresh()
	case cmdFocusNext:
		return m.cycleFocus(1), nil
	case cmdFocusPrev:
		return m.cycleFocus(-1), nil
	case cmdPendingCtrlW:
		m.pending = "ctrlw"
		return m, nil
	case cmdFocusLeft:
		return m.moveFocus(-1, 0), nil
	case cmdFocusDown:
		return m.moveFocus(0, 1), nil
	case cmdFocusUp:
		return m.moveFocus(0, -1), nil
	case cmdFocusRight:
		return m.moveFocus(1, 0), nil
	case cmdCtrlWZoom:
		m.zoomed = true
		m.status = "zoom"
		return m, nil
	case cmdCtrlWRestore:
		m.zoomed = false
		m.status = "restore"
		return m, nil

	case cmdHomeSecNext:
		m.moveHomeSec(1)
		return m, nil
	case cmdHomeSecPrev:
		m.moveHomeSec(-1)
		return m, nil
	case cmdHomeEnd:
		items := m.homeItems(homeSection(m.homeSec))
		if n := len(items); n > 0 {
			m.homeCur[m.homeSec] = n - 1
		}
		return m, nil
	case cmdDailyToday:
		return m.openDailyDate(m.todayID())

	case cmdNoteLinkNext:
		m.cycleLink(1)
		return m, nil
	case cmdNoteLinkPrev:
		m.cycleLink(-1)
		return m, nil
	case cmdNoteEnter:
		return m.followOrOpenBacklink()
	case cmdNoteBack:
		switch key {
		case "esc":
			return m.execNoteEsc()
		case "[":
			return m.execCmd(cmdPendingOpenBracket, msg)
		default:
			return m.historyGo(-1)
		}
	case cmdPendingOpenBracket:
		if isDailyNoteID(m.noteID()) {
			m.pending = "["
			return m, nil
		}
		return m.historyGo(-1)
	case cmdPendingCloseBracket:
		if key == "ctrl+i" {
			return m.historyGo(1)
		}
		if isDailyNoteID(m.noteID()) {
			m.pending = "]"
			return m, nil
		}
		return m.historyGo(1)
	case cmdDailyPrev:
		return m.openDailyShift(-1)
	case cmdDailyNext:
		return m.openDailyShift(1)
	}
	return m, nil
}

func (m Model) execMove(key string) (Model, tea.Cmd) {
	switch m.screen {
	case kindHome:
		switch key {
		case "j", "down":
			m.moveHome(1)
		case "k", "up":
			m.moveHome(-1)
		case "h", "left":
			m.moveHomeSec(-1)
		case "l", "right":
			m.moveHomeSec(1)
		}
		return m, nil
	case kindNote:
		switch key {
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
		case "h", "left":
			m.pane = paneMain
			return m, nil
		case "l", "right":
			m.pane = paneBacklinks
			return m, nil
		}
		return m, nil
	}
	switch key {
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
	case "h", "left":
		return m.keyH()
	case "l", "right":
		return m.keyL()
	}
	return m, nil
}

func (m Model) execMoveStart() (Model, tea.Cmd) {
	switch m.screen {
	case kindHome:
		m.homeCur[m.homeSec] = 0
		return m, nil
	case kindNote:
		m.noteScroll = 0
		return m, nil
	}
	if m.focus == focusPreview {
		m.previewScroll = 0
		return m, nil
	}
	m.moveToStart()
	return m.afterMove()
}

func (m Model) execMoveEnd() (Model, tea.Cmd) {
	switch m.screen {
	case kindHome:
		return m.execCmd(cmdHomeEnd, tea.KeyMsg{})
	case kindNote:
		m.noteScroll = 1 << 20
		return m, nil
	}
	if m.focus == focusPreview {
		m.previewScroll = 1 << 20
		return m, nil
	}
	m.moveToEnd()
	return m.afterMove()
}

func (m Model) execPage(dir int) (Model, tea.Cmd) {
	n := m.pageSize() * dir
	switch m.screen {
	case kindNote:
		if dir > 0 {
			m.noteScroll += n
		} else {
			m.noteScroll = max(0, m.noteScroll+n)
		}
		return m, nil
	}
	m.move(n)
	return m.afterMove()
}

func (m Model) execEnter() (Model, tea.Cmd) {
	switch m.screen {
	case kindHome:
		return m.enterHome()
	case kindNote:
		return m.followOrOpenBacklink()
	}
	return m.enterBrowse()
}

func (m Model) execNoteEsc() (Model, tea.Cmd) {
	if m.pane == paneBacklinks {
		m.pane = paneMain
		return m, nil
	}
	return m.historyGo(-1)
}
