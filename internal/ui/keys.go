package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Binding is one shortcut. Dispatch, help, and the footer all read this table.
type Binding struct {
	Section string
	Keys    string
	Desc    string
	Match   []string
	Pending string
	Cmd     keyCmd
	Footer  string
	NoHelp  bool
}

func k(section, keys, desc string, match []string, cmd keyCmd) Binding {
	return Binding{Section: section, Keys: keys, Desc: desc, Match: match, Cmd: cmd}
}

func kf(section, keys, desc string, match []string, cmd keyCmd, footer string) Binding {
	b := k(section, keys, desc, match, cmd)
	b.Footer = footer
	return b
}

func kn(section, keys, desc string, match []string, cmd keyCmd) Binding {
	b := k(section, keys, desc, match, cmd)
	b.NoHelp = true
	return b
}

func kp(section, keys, desc string, match []string, pending string, cmd keyCmd) Binding {
	b := k(section, keys, desc, match, cmd)
	b.Pending = pending
	return b
}

func kpf(section, keys, desc string, match []string, pending, footer string, cmd keyCmd) Binding {
	b := kp(section, keys, desc, match, pending, cmd)
	b.Footer = footer
	return b
}

func (b Binding) hide() Binding {
	b.NoHelp = true
	return b
}

// Keymap is the single source of truth for Perch's shortcuts.
// Navigation pickers live under the Space leader. ctrl-p and "," still work bare.
var Keymap = []Binding{
	kf("global", "ctrl+c", "quit (always, even while a request is pending)", []string{"ctrl+c"}, cmdQuitAlways, ""),
	kf("global", "q", "quit (browse / home / note; Space q is still queries)", []string{"q"}, cmdQuit, ""),
	kf("global", "?", "toggle this help", []string{"?"}, cmdHelp, "? help"),
	kf("global", "e", "open selected file in editor", []string{"e"}, cmdEditor, "e edit"),
	kf("global", ",", "open config at the current view", []string{","}, cmdConfig, ""),
	k("global", "S", "save the on-screen view as [views.name]", nil, cmdNone),

	kf("help", "j/k", "scroll this help", []string{"j", "k", "down", "up"}, cmdHelpDown, "j/k scroll"),
	kf("help", "q / esc / ?", "close", []string{"q", "esc", "?"}, cmdHelpClose, "q / esc close"),
	k("help", "ctrl-d / ctrl-u", "half-page down / up", []string{"ctrl+d", "ctrl+u"}, cmdHelpPageDown),
	k("help", "gg / G", "top / bottom", []string{"g", "G"}, cmdHelpTop),
	kp("help", "gg", "top", []string{"g"}, "g", cmdHelpTop).hide(),

	kf("focus", "ctrl-h/j/k/l", "move focus among panels", []string{"ctrl+h", "ctrl+j", "ctrl+k", "ctrl+l"}, cmdFocusLeft, "ctrl-hjkl panels"),
	k("focus", "ctrl-w h/j/k/l", "same as ctrl-h/j/k/l", []string{"ctrl+w"}, cmdPendingCtrlW),
	kp("focus", "ctrl-w h", "focus left", []string{"h", "left", "ctrl+h"}, "ctrlw", cmdFocusLeft).hide(),
	kp("focus", "ctrl-w j", "focus down", []string{"j", "down", "ctrl+j"}, "ctrlw", cmdFocusDown).hide(),
	kp("focus", "ctrl-w k", "focus up", []string{"k", "up", "ctrl+k"}, "ctrlw", cmdFocusUp).hide(),
	kp("focus", "ctrl-w l", "focus right", []string{"l", "right", "ctrl+l"}, "ctrlw", cmdFocusRight).hide(),
	kf("focus", "tab / shift-tab", "cycle panels", []string{"tab", "shift+tab"}, cmdFocusNext, ""),
	kp("focus", "ctrl-w o", "zoom focused panel", []string{"o"}, "ctrlw", cmdCtrlWZoom),
	kpf("focus", "ctrl-w =", "restore splits", []string{"="}, "ctrlw", "ctrl-w = restore", cmdCtrlWRestore),

	kf("browse", "hjkl / arrows", "move inside the focused panel", []string{"h", "j", "k", "l", "left", "right", "up", "down"}, cmdMove, "jk list"),
	k("browse", "gg / G", "top / bottom", []string{"g", "G"}, cmdPendingG),
	kp("browse", "gg", "top", []string{"g"}, "g", cmdMoveStart).hide(),
	kp("browse", "gh", "home", []string{"h"}, "g", cmdHome).hide(),
	k("browse", "ctrl-d / ctrl-u", "half-page down / up", []string{"ctrl+d", "ctrl+u"}, cmdPageDown),
	kf("browse", "enter", "open note, or move to the bound panel", []string{"enter"}, cmdEnter, "enter"),
	kf("browse", "v", "toggle selection and move down", []string{"v"}, cmdSelectToggle, "v sel"),
	kf("browse", "V", "range-select (j/k extend; v/V commit)", []string{"V"}, cmdSelectRange, "V range"),
	k("browse", "ctrl-a", "select all visible rows", []string{"ctrl+a", "ctrl-a"}, cmdSelectAll),
	kf("browse", "s", "set / edit field or trait (selection if any)", []string{"s"}, cmdSet, "s set"),
	kf("browse", "x", "toggle / cycle trait value (selection if any)", []string{"x"}, cmdTraitFast, "x"),
	kf("browse", "H / L", "move board card(s) to previous / next column", []string{"H", "L"}, cmdBoardLeft, "H/L card"),
	kf("browse", "u", "restore last trashed object (one-shot)", []string{"u"}, cmdRestoreLast, "u restore"),
	k("browse", "space t", "type picker (schema types)", nil, cmdNone),
	k("browse", "space d", "daily-note date picker", nil, cmdNone),
	k("browse", "space q", "saved query picker", nil, cmdNone),
	k("browse", "space v / space l", "views and layouts picker", nil, cmdNone),
	kf("browse", "ctrl-p / space f", "fuzzy notes picker", []string{"ctrl+p"}, cmdNotesPicker, ""),
	k("browse", "space s", "full-text content search", nil, cmdNone),
	kf("browse", "space a", "actions (this view, then add trait / set field / move / delete / trash)", nil, cmdNone, "space a"),
	k("browse", "space a a", "add a trait to the selected row", nil, cmdNone),
	k("browse", "space a s", "set a field on the cursor object", nil, cmdNone),
	k("browse", "space a t", "open trash listing", nil, cmdNone),
	kf("browse", "space n", "new object (pinned types, n type picker)", nil, cmdNone, "space n"),
	k("browse", "space S", "schema (add/rename/remove type, field, trait)", nil, cmdNone),
	k("browse", "space q x", "remove the selected saved query", nil, cmdNone),
	k("browse", "space ,", "open config at the current view", nil, cmdNone),
	k("browse", "space h / gh", "home", nil, cmdNone),
	k("browse", "space space", "navigation menu", nil, cmdNone),
	k("browse", "/", "fuzzy search in current view", []string{"/", "slash", "alt+/"}, cmdStartSearch),
	k("browse", "[ / ctrl-o", "back in history (or home)", []string{"[", "ctrl+o"}, cmdHistoryBack),
	k("browse", "] / ctrl-i", "forward in history", []string{"]", "ctrl+i"}, cmdHistoryForward),
	kf("browse", "esc / backspace", "clear selection, then search / unfocus / unzoom / back", []string{"esc", "backspace"}, cmdUnwind, "esc clear"),
	kf("browse", "n / N", "next / previous search hit", []string{"n", "N"}, cmdSearchNext, "n/N next"),
	kf("browse", ".", "cycle date granularity (day/week/month)", []string{"."}, cmdCycleGran, ". gran"),
	k("browse", "p", "toggle preview pane", []string{"p"}, cmdTogglePreview),
	k("browse", ":", "run an ad-hoc RQL query", []string{":"}, cmdRQL),
	k("browse", "r", "refresh (and reload config)", []string{"r"}, cmdRefresh),
	kf("browse", "ctrl-f", "load more rows", []string{"ctrl+f"}, cmdLoadMore, "ctrl-f more"),
	kf("browse", "space", "leader (t/d/q/v/l/f/s/a/n/S/, / space)", []string{" ", "space"}, cmdLeader, "space …"),
	kn("browse", "tab", "cycle panels", []string{"tab", "shift+tab"}, cmdFocusNext),
	kn("browse", "ctrl-w", "window prefix", []string{"ctrl+w"}, cmdPendingCtrlW),
	kn("browse", "ctrl-h", "focus left", []string{"ctrl+h"}, cmdFocusLeft),
	kn("browse", "ctrl-j", "focus down", []string{"ctrl+j"}, cmdFocusDown),
	kn("browse", "ctrl-k", "focus up", []string{"ctrl+k"}, cmdFocusUp),
	kn("browse", "ctrl-l", "focus right", []string{"ctrl+l"}, cmdFocusRight),
	kn("browse", "S", "save view", []string{"S"}, cmdSaveView),

	kpf("leader", "space h", "home", []string{"h"}, "space", "h home", cmdHome),
	kpf("leader", "space t", "type picker", []string{"t"}, "space", "t types", cmdTypePicker),
	kpf("leader", "space d", "daily-note date picker", []string{"d"}, "space", "d daily", cmdDailyPicker),
	kpf("leader", "space q", "saved query picker", []string{"q"}, "space", "q queries", cmdQueryPicker),
	kpf("leader", "space v / space l", "views and layouts", []string{"v", "l"}, "space", "v/l views", cmdViewsPicker),
	kpf("leader", "space f", "notes picker", []string{"f"}, "space", "f notes", cmdNotesPicker),
	kpf("leader", "space s", "full-text content search", []string{"s"}, "space", "s search", cmdSearchPicker),
	kpf("leader", "space a", "view actions", []string{"a"}, "space", "a actions", cmdActionsPicker),
	kpf("leader", "space n", "new object", []string{"n"}, "space", "n new", cmdNewLeader),
	kpf("leader", "space S", "schema", []string{"S"}, "space", "S schema", cmdSchemaLeader),
	kpf("leader", "space ,", "open config at this view", []string{","}, "space", ", config", cmdConfig),
	kpf("leader", "space space", "navigation menu", []string{" ", "space"}, "space", "space menu", cmdNavPicker),
	kpf("leader", "esc", "cancel", []string{"esc"}, "space", "esc cancel", cmdLeaderCancel),
	kp("leader", "/", "fuzzy search", []string{"/", "slash", "alt+/"}, "space", cmdStartSearch).hide(),

	kf("note", "esc / backspace / [ / ctrl-o", "backlinks → note, then previous screen", []string{"esc", "backspace", "[", "ctrl+o"}, cmdNoteBack, "esc back"),
	k("note", "] / ctrl-i", "forward in history", []string{"]", "ctrl+i"}, cmdPendingCloseBracket),
	k("note", "space h / gh", "home", nil, cmdNone),
	k("note", "/", "fuzzy search in browse", []string{"/", "slash", "alt+/"}, cmdStartSearch),
	kf("note", "hjkl / arrows", "scroll / backlinks", []string{"h", "j", "k", "l", "left", "right", "up", "down"}, cmdMove, "hjkl"),
	k("note", "gg / G", "top / bottom", []string{"g", "G"}, cmdPendingG),
	kp("note", "gg", "top", []string{"g"}, "g", cmdMoveStart).hide(),
	kp("note", "gh", "home", []string{"h"}, "g", cmdHome).hide(),
	k("note", "ctrl-d / ctrl-u", "half-page", []string{"ctrl+d", "ctrl+u"}, cmdPageDown),
	kf("note", "tab / shift-tab", "cycle wiki links", []string{"tab", "shift+tab"}, cmdNoteLinkNext, "tab link"),
	kf("note", "enter", "follow link / open backlink", []string{"enter"}, cmdNoteEnter, "enter follow"),
	kf("note", "[d / ]d", "previous / next daily note", nil, cmdNone, "[d ]d day"),
	k("note", "s", "set / edit field", []string{"s"}, cmdSet),
	k("note", "u", "restore last trashed object (one-shot)", []string{"u"}, cmdRestoreLast),
	k("note", "e", "open in editor", []string{"e"}, cmdEditor),
	k("note", "r", "refresh", []string{"r"}, cmdRefresh),
	k("note", "space t", "type picker", nil, cmdNone),
	k("note", "space d", "daily-note date picker", nil, cmdNone),
	k("note", "space q", "saved query picker", nil, cmdNone),
	k("note", "space v", "views and layouts picker", nil, cmdNone),
	k("note", "ctrl-p / space f", "notes picker", []string{"ctrl+p"}, cmdNotesPicker),
	k("note", "space s", "full-text content search", nil, cmdNone),
	k("note", "space a", "view actions", nil, cmdNone),
	k("note", "space n", "new object", nil, cmdNone),
	k("note", "space S", "schema", nil, cmdNone),
	k("note", "space space", "navigation menu", nil, cmdNone),
	k("note", ",", "open config at this view", []string{","}, cmdConfig),
	kn("note", "space", "leader", []string{" ", "space"}, cmdLeader),
	kn("note", "G", "bottom", []string{"G"}, cmdMoveEnd),
	kp("note", "[d", "previous daily", []string{"d"}, "[", cmdDailyPrev).hide(),
	kp("note", "]d", "next daily", []string{"d"}, "]", cmdDailyNext).hide(),

	kf("search", "enter", "keep filter; n/N still jump remaining hits", []string{"enter"}, cmdNone, "enter keep"),
	kf("search", "esc", "clear search", []string{"esc"}, cmdNone, "esc clear"),
	k("search", "backspace", "delete", []string{"backspace"}, cmdNone),

	kf("picker", "j/k / ctrl-n/p", "move", []string{"j", "k", "down", "up", "ctrl+n", "ctrl+p"}, cmdNone, "j/k"),
	kf("picker", "enter", "open selection", []string{"enter"}, cmdNone, "enter"),
	kf("picker", "e", "open note in editor (notes picker)", []string{"e"}, cmdNone, "e edit"),
	kf("picker", "t", "open trash listing (actions picker)", []string{"t"}, cmdNone, "t trash"),
	kf("picker", "x", "remove selected saved query (query picker)", []string{"x"}, cmdNone, "x remove"),
	kf("picker", "esc", "close / previous step", []string{"esc"}, cmdNone, "esc"),

	kf("daily", "h/l", "previous / next day", []string{"h", "l", "left", "right"}, cmdNone, "h/l day"),
	kf("daily", "j/k", "previous / next week", []string{"j", "k", "down", "up"}, cmdNone, "j/k week"),
	kf("daily", "H/L or [ / ]", "previous / next month", []string{"H", "L", "[", "]"}, cmdNone, "H/L month"),
	kf("daily", "t", "today", []string{"t"}, cmdNone, "t today"),
	kf("daily", "tab", "type a date (ISO, today, +3d, monday)", []string{"tab"}, cmdNone, "tab type"),
	kf("daily", "enter", "confirm date", []string{"enter"}, cmdNone, "enter"),
	kf("daily", "ctrl-d", "unset optional date field", []string{"ctrl+d"}, cmdNone, "ctrl-d unset"),
	kf("daily", "q / esc", "close", []string{"q", "esc"}, cmdNone, "esc"),

	kf("args", "enter", "next argument / run query", []string{"enter"}, cmdNone, "enter next"),
	kf("args", "esc", "previous argument / queries", []string{"esc"}, cmdNone, "esc back"),

	kf("mutate", "enter", "confirm value / apply", []string{"enter"}, cmdNone, "enter confirm"),
	kf("mutate", "esc", "previous step / cancel", []string{"esc"}, cmdNone, "esc cancel"),
	kf("mutate", "ctrl-d", "unset optional field", []string{"ctrl+d"}, cmdNone, "ctrl-d unset"),

	kf("home", "h/l / tab", "switch dashboard section", []string{"h", "l", "left", "right", "tab", "shift+tab"}, cmdHomeSecNext, "h/l"),
	kf("home", "j/k", "move in section", []string{"j", "k", "up", "down"}, cmdMove, "jk"),
	kf("home", "enter", "open selected view, type, or query", []string{"enter"}, cmdEnter, "enter"),
	kf("home", "d", "today's daily note", []string{"d"}, cmdDailyToday, "d today"),
	kf("home", "f / ctrl-p", "find notes", []string{"f", "ctrl+p"}, cmdNotesPicker, "f find"),
	kf("home", "s / /", "content search", []string{"s", "/", "slash", "alt+/"}, cmdSearchPicker, "s search"),
	kf("home", ":", "run RQL", []string{":"}, cmdRQL, ": rql"),
	kf("home", "a", "actions", []string{"a"}, cmdActionsPicker, "a actions"),
	k("home", "u", "restore last trashed object (one-shot)", []string{"u"}, cmdRestoreLast),
	kf("home", "space n", "new object", nil, cmdNone, "space n"),
	k("home", "space S", "schema", nil, cmdNone),
	k("home", ",", "edit config", []string{","}, cmdConfig),
	k("home", "space h / gh", "home", nil, cmdNone),
	k("home", "[ / ]", "back / forward", []string{"[", "]", "ctrl+o", "ctrl+i", "esc", "backspace"}, cmdHistoryBack),
	k("home", "r", "refresh", []string{"r"}, cmdRefresh),
	kn("home", "space", "leader", []string{" ", "space"}, cmdLeader),
	kn("home", "g", "pending g", []string{"g"}, cmdPendingG),
	kp("home", "gg", "top", []string{"g"}, "g", cmdMoveStart).hide(),
	kp("home", "gh", "home", []string{"h"}, "g", cmdHome).hide(),
	kn("home", "G", "bottom", []string{"G"}, cmdMoveEnd),
	kn("home", "ctrl-w", "window prefix", []string{"ctrl+w"}, cmdPendingCtrlW),

	kf("new", "n", "type picker", []string{"n"}, cmdNone, "n picker"),
	kf("new", "pinned keys", "create that type (from [create.keys])", nil, cmdNone, "pinned"),
	kf("new", "esc", "close", []string{"esc"}, cmdNone, "esc"),

	kf("schema", "T / f / A", "new type, add field, add trait type", []string{"T", "f", "A"}, cmdNone, "T/f/A add"),
	kf("schema", "r / F", "rename type / field", []string{"r", "F"}, cmdNone, "r/F rename"),
	kf("schema", "x / d / t", "remove type / field / trait", []string{"x", "d", "t"}, cmdNone, "x/d/t remove"),
	kf("schema", "esc", "close", []string{"esc"}, cmdNone, "esc"),

	kf("create", "tab / shift-tab", "next / previous field", []string{"tab", "shift+tab"}, cmdNone, ""),
	kf("create", "j/k", "move when not editing", []string{"j", "k", "down", "up"}, cmdNone, "j/k field"),
	kf("create", "enter", "edit the focused field", []string{"enter"}, cmdNone, "enter edit"),
	kf("create", "ctrl+s", "submit", []string{"ctrl+s"}, cmdNone, "ctrl+s submit"),
	kf("create", "esc", "cancel (confirms if anything was entered)", []string{"esc"}, cmdNone, "esc"),
}

func (b Binding) matches(key string, msg tea.KeyMsg) bool {
	for _, id := range b.Match {
		if id == key {
			return true
		}
		if (id == "/" || id == "slash" || id == "alt+/") && isSlash(msg) {
			return true
		}
		if (id == " " || id == "space") && isSpace(msg) {
			return true
		}
	}
	return false
}

func (m Model) keySection() string {
	switch m.overlay {
	case overlayHelp:
		return "help"
	case overlaySearch:
		return "search"
	case overlayPicker:
		return "picker"
	case overlayDate:
		return "daily"
	case overlayArgs:
		return "args"
	case overlayPrompt, overlayConfirm, overlaySave:
		return "mutate"
	case overlayWhich:
		if m.which == whichNew {
			return "new"
		}
		return "schema"
	case overlayForm:
		return "create"
	}
	if m.pending == "space" {
		return "leader"
	}
	switch m.screen {
	case kindHome:
		return "home"
	case kindNote:
		return "note"
	default:
		return "browse"
	}
}

func (m Model) dispatchKey(msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	key := keyIdent(msg)
	sec := m.keySection()
	pending := m.pending

	if pending != "" && pending != "space" {
		for _, b := range Keymap {
			if b.Pending != pending {
				continue
			}
			if !sectionLive(b.Section, sec) {
				continue
			}
			if !b.matches(key, msg) || b.Cmd == cmdNone {
				continue
			}
			m.pending = ""
			m2, cmd := m.execBound(b, msg)
			return m2, cmd, true
		}
		m.pending = ""
		if pending == "ctrlw" {
			return m, nil, true
		}
		if pending == "[" || pending == "]" {
			m2, cmd := m.historyGo(-1)
			return m2, cmd, true
		}
		pending = ""
	}

	if pending == "space" {
		for _, b := range Keymap {
			if b.Pending != "space" {
				continue
			}
			if !b.matches(key, msg) || b.Cmd == cmdNone {
				continue
			}
			m.pending = ""
			m2, cmd := m.execBound(b, msg)
			return m2, cmd, true
		}
		m.pending = ""
		return m, nil, true
	}

	for _, b := range Keymap {
		if b.Pending != "" {
			continue
		}
		if !sectionLive(b.Section, sec) {
			continue
		}
		if !b.matches(key, msg) || b.Cmd == cmdNone {
			continue
		}
		m2, cmd := m.execBound(b, msg)
		return m2, cmd, true
	}
	return m, nil, false
}

func sectionLive(bindSec, active string) bool {
	if bindSec == active {
		return true
	}
	switch active {
	case "browse":
		return bindSec == "global" || bindSec == "focus"
	case "home", "note":
		return bindSec == "global"
	case "leader":
		return bindSec == "leader"
	}
	return false
}

func (m Model) execBound(b Binding, msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch b.Cmd {
	case cmdHelpDown:
		if key == "k" || key == "up" {
			return m.execCmd(cmdHelpUp, msg)
		}
		return m.execCmd(cmdHelpDown, msg)
	case cmdHelpPageDown:
		if key == "ctrl+u" {
			return m.execCmd(cmdHelpPageUp, msg)
		}
		return m.execCmd(cmdHelpPageDown, msg)
	case cmdHelpTop:
		if key == "G" {
			return m.execCmd(cmdHelpBottom, msg)
		}
		if key == "g" && m.pending != "g" {
			m.pending = "g"
			return m, nil
		}
		return m.execCmd(cmdHelpTop, msg)
	case cmdPageDown:
		if key == "ctrl+u" {
			return m.execCmd(cmdPageUp, msg)
		}
		return m.execCmd(cmdPageDown, msg)
	case cmdPendingG:
		if key == "G" {
			return m.execCmd(cmdMoveEnd, msg)
		}
		return m.execCmd(cmdPendingG, msg)
	case cmdBoardLeft:
		if key == "L" {
			return m.execCmd(cmdBoardRight, msg)
		}
		return m.execCmd(cmdBoardLeft, msg)
	case cmdFocusLeft:
		switch key {
		case "j", "down", "ctrl+j":
			return m.execCmd(cmdFocusDown, msg)
		case "k", "up", "ctrl+k":
			return m.execCmd(cmdFocusUp, msg)
		case "l", "right", "ctrl+l":
			return m.execCmd(cmdFocusRight, msg)
		}
		return m.execCmd(cmdFocusLeft, msg)
	case cmdFocusNext:
		if key == "shift+tab" {
			return m.execCmd(cmdFocusPrev, msg)
		}
		return m.execCmd(cmdFocusNext, msg)
	case cmdHomeSecNext:
		if key == "h" || key == "left" || key == "shift+tab" {
			return m.execCmd(cmdHomeSecPrev, msg)
		}
		return m.execCmd(cmdHomeSecNext, msg)
	case cmdSearchNext:
		if key == "N" {
			return m.execCmd(cmdSearchPrev, msg)
		}
		return m.execCmd(cmdSearchNext, msg)
	case cmdNoteLinkNext:
		if key == "shift+tab" {
			return m.execCmd(cmdNoteLinkPrev, msg)
		}
		return m.execCmd(cmdNoteLinkNext, msg)
	case cmdHistoryBack:
		if key == "]" || key == "ctrl+i" {
			return m.execCmd(cmdHistoryForward, msg)
		}
		return m.execCmd(cmdHistoryBack, msg)
	case cmdNoteBack:
		if key == "]" || key == "ctrl+i" {
			return m.execCmd(cmdHistoryForward, msg)
		}
		return m.execCmd(cmdNoteBack, msg)
	}
	return m.execCmd(b.Cmd, msg)
}

func footerKeys(m Model) string {
	return packFooter(footerParts(m), m.width)
}

func footerParts(m Model) []string {
	if m.pending == "space" {
		return footerFrom("leader", m, nil)
	}
	switch m.overlay {
	case overlayHelp:
		return footerFrom("help", m, nil)
	case overlaySearch:
		parts := footerFrom("search", m, nil)
		parts = append(parts, chipOf("browse", "n / N"))
		return compactFooter(parts)
	case overlayPicker:
		parts := []string{chipOf("picker", "j/k / ctrl-n/p"), chipOf("picker", "enter")}
		if m.pickerKind == pickerNav {
			return append(parts, chipOf("picker", "esc"))
		}
		if m.pickerKind == pickerQueries {
			return []string{chipOf("picker", "j/k / ctrl-n/p"), chipOf("picker", "enter"), chipOf("picker", "x"), chipOf("picker", "esc")}
		}
		if m.pickerKind == pickerActions {
			return []string{chipOf("picker", "j/k / ctrl-n/p"), "a trait", "s set", chipOf("picker", "t"), chipOf("picker", "enter"), chipOf("picker", "esc")}
		}
		if m.pickerKind == pickerTrash {
			return []string{chipOf("picker", "j/k / ctrl-n/p"), "enter restore", chipOf("picker", "esc")}
		}
		if m.mut.optional && (m.pickerKind == pickerValues || m.pickerKind == pickerRefs) {
			return append(parts, chipOf("mutate", "ctrl-d"), chipOf("picker", "esc"))
		}
		return append(parts, chipOf("picker", "e"), chipOf("picker", "esc"))
	case overlayDate:
		parts := footerFrom("daily", m, map[string]bool{"ctrl-d": m.mut.optional && (m.datePurpose == "value" || m.datePurpose == "input" || m.datePurpose == "form")})
		return parts
	case overlayRQL:
		return []string{"enter run", "esc"}
	case overlayArgs:
		return footerFrom("args", m, nil)
	case overlaySave:
		return []string{"enter write", "esc"}
	case overlayPrompt:
		return footerFrom("mutate", m, nil)
	case overlayConfirm:
		if m.mut.resultOnly {
			return []string{"enter / esc"}
		}
		return []string{"enter apply", "esc cancel"}
	case overlayWhich:
		if m.which == whichNew {
			return footerFrom("new", m, nil)
		}
		return footerFrom("schema", m, nil)
	case overlayForm:
		return footerFrom("create", m, nil)
	}
	if m.screen == kindHome {
		return compactFooter([]string{
			chipOf("home", "h/l / tab"), chipOf("home", "j/k"), chipOf("home", "enter"),
			"space " + chipOf("leader", "space q"), chipOf("home", "d"), chipOf("home", "f / ctrl-p"), chipOf("home", "s / /"),
			chipOf("home", ":"), chipOf("home", "space n"), chipOf("home", "a"),
			chipOf("global", "?"),
		})
	}
	if m.screen == kindNote {
		parts := []string{chipOf("note", "hjkl / arrows"), chipOf("note", "tab / shift-tab"), chipOf("note", "enter")}
		if isDailyNoteID(m.noteID()) {
			parts = append(parts, chipOf("note", "[d / ]d"))
		}
		parts = append(parts, "s set", "e edit", "[ ] hist", chipOf("browse", "space"), chipOf("note", "esc / backspace / [ / ctrl-o"), chipOf("global", "?"))
		return compactFooter(parts)
	}
	return append(focusFooterParts(m), panelFooterParts(m)...)
}

func footerFrom(section string, m Model, allow map[string]bool) []string {
	var out []string
	seen := map[string]bool{}
	for _, b := range Keymap {
		if b.Section != section || b.Footer == "" {
			continue
		}
		if allow != nil {
			if ok, present := allow[b.Keys]; present && !ok {
				continue
			}
			if ok, present := allow[b.MatchKey()]; present && !ok {
				continue
			}
		}
		if seen[b.Footer] {
			continue
		}
		seen[b.Footer] = true
		out = append(out, b.footerChip(m))
	}
	return compactFooter(out)
}

func (b Binding) MatchKey() string {
	if len(b.Match) == 0 {
		return ""
	}
	return b.Match[0]
}

func (b Binding) footerChip(m Model) string {
	if b.Section == "browse" && b.Keys == "hjkl / arrows" {
		p := m.p()
		switch {
		case p != nil && p.spec.Kind == kindBoard:
			return "hjkl board"
		case p != nil && p.spec.Kind == kindDate:
			return "jk dates"
		}
		return "jk list"
	}
	return b.Footer
}

func chipOf(section, keys string) string {
	for _, b := range Keymap {
		if b.Section == section && b.Keys == keys && b.Footer != "" {
			return b.Footer
		}
	}
	return ""
}

func compactFooter(parts []string) []string {
	out := parts[:0]
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func focusFooterParts(m Model) []string {
	if m.zoomed {
		return []string{chipOf("focus", "ctrl-w =")}
	}
	if len(m.panes) > 1 || m.previewOn {
		return []string{chipOf("focus", "ctrl-h/j/k/l")}
	}
	return nil
}

func panelFooterParts(m Model) []string {
	if m.focus == focusPreview {
		return []string{"j/k scroll", "h back", chipOf("global", "e"), "p close", chipOf("global", "?")}
	}
	p := m.p()
	var parts []string
	parts = append(parts, viewActionParts(m)...)
	if p.hasMarks() {
		parts = append(parts,
			"v toggle",
			chipOf("browse", "V"),
			chipOf("browse", "esc / backspace"),
			chipOf("browse", "s"),
			chipOf("browse", "x"),
		)
		if p.spec.Kind == kindBoard {
			parts = append(parts, "H/L")
		}
		return append(compactFooter(parts), chipOf("browse", "space a"), chipOf("global", "?"))
	}
	move := Binding{Section: "browse", Keys: "hjkl / arrows", Footer: "jk list"}.footerChip(m)
	parts = append(parts, move)
	if p.spec.Kind == kindBoard {
		parts = append(parts, chipOf("browse", "H / L"))
	}
	if p.spec.Kind == kindDate {
		parts = append(parts, chipOf("browse", "."))
	}
	if p.spec.Kind == kindCalendar {
		parts = append(parts, "h/l day")
	}
	if p.spec.Kind == kindLinks {
		parts = append(parts, "jk tree")
	}
	parts = append(parts, chipOf("browse", "enter"), chipOf("browse", "v"), chipOf("browse", "s"), chipOf("browse", "space n"))
	if p.hasMore {
		parts = append(parts, chipOf("browse", "ctrl-f"))
	}
	parts = append(parts, chipOf("global", "?"))
	return compactFooter(parts)
}

func viewActionParts(m Model) []string {
	acts := m.paneActions()
	if len(acts) == 0 {
		return nil
	}
	out := make([]string, 0, 4)
	for i, a := range acts {
		if i >= 3 {
			out = append(out, "…")
			break
		}
		out = append(out, a.Key+" "+a.Label)
	}
	return out
}

func packFooter(parts []string, width int) string {
	if width <= 0 {
		width = 80
	}
	var b strings.Builder
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		next := p
		if b.Len() > 0 {
			next = b.String() + "  " + p
		}
		if lipgloss.Width(next) > width {
			if b.Len() == 0 {
				return truncate(p, width)
			}
			break
		}
		if b.Len() > 0 {
			b.WriteString("  ")
		}
		b.WriteString(p)
	}
	return b.String()
}

func helpSectionsFor(m Model) map[string]bool {
	want := map[string]bool{"global": true, "new": true, "schema": true, "leader": true}
	switch m.screen {
	case kindNote:
		want["note"] = true
	case kindHome:
		want["home"] = true
	default:
		want["browse"] = true
		want["focus"] = true
	}
	if m.overlay == overlayForm {
		want["create"] = true
	}
	return want
}

// keyIdent is the string we switch on for bindings.
//
// Bubble Tea usually reports printable keys as KeyRunes, so String() is the
// character ("/", "a", …). On some terminals — notably macOS Terminal.app —
// punctuation such as '/' arrives as a named KeyType equal to the ASCII
// code. That form is not in Bubble Tea's keyNames map, so String() is empty
// and a `case "/"` never matches. Fall back to the printable rune.
func keyIdent(msg tea.KeyMsg) string {
	if s := msg.String(); s != "" {
		return s
	}
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 {
		return string(msg.Runes)
	}
	r := rune(msg.Type)
	if r >= 32 && r < 127 {
		return string(r)
	}
	return ""
}

func isSpace(msg tea.KeyMsg) bool {
	switch keyIdent(msg) {
	case " ", "space":
		return true
	}
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == ' ' {
		return true
	}
	return false
}

func isSlash(msg tea.KeyMsg) bool {
	switch keyIdent(msg) {
	case "/", "slash", "alt+/":
		return true
	}
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == '/' {
		return true
	}
	return false
}

// typedText is printable input for search / RQL / picker / args overlays.
func typedText(msg tea.KeyMsg) string {
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 {
		return string(msg.Runes)
	}
	id := keyIdent(msg)
	if len(id) != 1 {
		return ""
	}
	r := rune(id[0])
	if r >= 32 && r < 127 {
		return id
	}
	return ""
}
