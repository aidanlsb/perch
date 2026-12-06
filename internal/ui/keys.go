package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Binding is one documented key. Help, footer, and tests share this table.
type Binding struct {
	Section string
	Keys    string
	Desc    string
}

// Keymap is the single source of truth for Perch's shortcuts.
// Navigation pickers live under the Space leader. ctrl-p and "," still work bare.
var Keymap = []Binding{
	{"global", "ctrl+c", "quit"},
	{"global", "?", "toggle this help"},
	{"global", "e", "open selected file in editor"},
	{"global", ",", "open config at the current view"},
	{"global", "S", "save the on-screen view as [views.name]"},

	{"help", "j/k", "scroll this help"},
	{"help", "q / esc / ?", "close"},

	{"focus", "ctrl-h/j/k/l", "move focus among panels"},
	{"focus", "ctrl-w h/j/k/l", "same as ctrl-h/j/k/l"},
	{"focus", "tab / shift-tab", "cycle panels"},
	{"focus", "ctrl-w o", "zoom focused panel"},
	{"focus", "ctrl-w =", "restore splits"},

	{"browse", "hjkl / arrows", "move inside the focused panel"},
	{"browse", "gg / G", "top / bottom"},
	{"browse", "ctrl-d / ctrl-u", "half-page down / up"},
	{"browse", "enter", "open note, or move to the bound panel"},
	{"browse", "v", "toggle selection and move down"},
	{"browse", "V", "range-select (j/k extend; v/V commit)"},
	{"browse", "ctrl-a", "select all visible rows"},
	{"browse", "s", "set / edit field or trait (selection if any)"},
	{"browse", "x", "toggle / cycle trait value (selection if any)"},
	{"browse", "c", "create a new object"},
	{"browse", "H / L", "move board card(s) to previous / next column"},
	{"browse", "space t", "type picker (schema types)"},
	{"browse", "space d", "daily-note date picker"},
	{"browse", "space q", "saved query picker"},
	{"browse", "space v / space l", "views and layouts picker"},
	{"browse", "ctrl-p / space f", "fuzzy notes picker"},
	{"browse", "space s", "full-text content search"},
	{"browse", "space a", "actions (this view, then create / edit / schema)"},
	{"browse", "space ,", "open config at the current view"},
	{"browse", "space h / gh", "home"},
	{"browse", "space space", "navigation menu"},
	{"browse", "/", "fuzzy search in current view"},
	{"browse", "[ / ctrl-o", "back in history (or home)"},
	{"browse", "] / ctrl-i", "forward in history"},
	{"browse", "esc / backspace", "clear selection, then search / unfocus / unzoom / back"},
	{"browse", "n / N", "next / previous search hit"},
	{"browse", ".", "cycle date granularity (day/week/month)"},
	{"browse", "p", "toggle preview pane"},
	{"browse", ":", "run an ad-hoc RQL query"},
	{"browse", "r", "refresh (and reload config)"},
	{"browse", "space", "leader (t/d/q/v/l/f/s/a/, / space)"},
	{"browse", "esc", "clear selection / search / close overlay / cancel leader"},

	{"leader", "space h", "home"},
	{"leader", "space t", "type picker"},
	{"leader", "space d", "daily-note date picker"},
	{"leader", "space q", "saved query picker"},
	{"leader", "space v / space l", "views and layouts"},
	{"leader", "space f", "notes picker"},
	{"leader", "space s", "full-text content search"},
	{"leader", "space a", "actions"},
	{"leader", "space ,", "open config at this view"},
	{"leader", "space space", "navigation menu"},
	{"leader", "esc", "cancel"},

	{"note", "esc / backspace / [ / ctrl-o", "backlinks → note, then previous screen"},
	{"note", "] / ctrl-i", "forward in history"},
	{"note", "space h / gh", "home"},
	{"note", "/", "fuzzy search in browse"},
	{"note", "hjkl / arrows", "scroll / backlinks"},
	{"note", "gg / G", "top / bottom"},
	{"note", "ctrl-d / ctrl-u", "half-page"},
	{"note", "tab / shift-tab", "cycle wiki links"},
	{"note", "enter", "follow link / open backlink"},
	{"note", "[d / ]d", "previous / next daily note"},
	{"note", "s", "set / edit field"},
	{"note", "e", "open in editor"},
	{"note", "r", "refresh"},
	{"note", "space t", "type picker"},
	{"note", "space d", "daily-note date picker"},
	{"note", "space q", "saved query picker"},
	{"note", "space v", "views and layouts picker"},
	{"note", "ctrl-p / space f", "notes picker"},
	{"note", "space s", "full-text content search"},
	{"note", "space a", "actions"},
	{"note", "space space", "navigation menu"},
	{"note", ",", "open config at this view"},

	{"search", "enter", "keep search; n/N still jump"},
	{"search", "esc", "clear search"},
	{"search", "backspace", "delete"},

	{"picker", "j/k / ctrl-n/p", "move"},
	{"picker", "enter", "open selection"},
	{"picker", "e", "open note in editor (notes picker)"},
	{"picker", "esc", "close / previous step"},

	{"daily", "h/l", "previous / next day"},
	{"daily", "j/k", "previous / next week"},
	{"daily", "t", "today"},
	{"daily", "enter", "open or create that day's daily note"},
	{"daily", "ctrl-d", "unset optional date field"},
	{"daily", "q / esc", "close"},

	{"args", "enter", "next argument / run query"},
	{"args", "esc", "previous argument / queries"},

	{"mutate", "enter", "confirm value / apply"},
	{"mutate", "esc", "previous step / cancel"},

	{"home", "h/l / tab", "switch dashboard section"},
	{"home", "j/k", "move in section"},
	{"home", "enter", "open selected view, type, or query"},
	{"home", "d", "today's daily note"},
	{"home", "f / ctrl-p", "find notes"},
	{"home", "s / /", "content search"},
	{"home", ":", "run RQL"},
	{"home", "c", "new object"},
	{"home", "a", "actions"},
	{"home", ",", "edit config"},
	{"home", "space h / gh", "home"},
	{"home", "[ / ]", "back / forward"},
	{"mutate", "ctrl-d", "unset optional field"},
}

const leaderFooter = "space  space menu  h home  a actions  v/l views  t types  q queries  d daily  f notes  s search  , config  esc cancel"

func footerKeys(m Model) string {
	if m.pending == "space" {
		return leaderFooter
	}
	switch m.overlay {
	case overlayHelp:
		return "help  j/k  q / esc close"
	case overlaySearch:
		return "search  enter keep  n/N next  esc clear"
	case overlayPicker:
		if m.pickerKind == pickerNav {
			return "navigate  j/k  enter  esc"
		}
		if m.pickerKind == pickerActions {
			return "actions  j/k  enter  esc"
		}
		if m.mut.optional && (m.pickerKind == pickerValues || m.pickerKind == pickerRefs) {
			return "picker  j/k  enter  ctrl-d unset  esc"
		}
		return "picker  j/k  enter  e edit  esc"
	case overlayDate:
		if m.datePurpose == "value" {
			return "date  h/l day  j/k week  t today  enter set  ctrl-d unset  esc"
		}
		return "daily  h/l day  j/k week  t today  enter open  esc"
	case overlayRQL:
		return "query  enter run  esc"
	case overlayArgs:
		return "args  enter next  esc back"
	case overlaySave:
		return "save view  enter write  esc"
	case overlayPrompt:
		return "enter confirm  esc cancel"
	case overlayConfirm:
		return "enter apply  esc cancel"
	}
	if m.screen == kindHome {
		return "h/l sections  jk  enter  d today  f find  s search  : rql  c new  a actions  , config  [ ] hist  space …  ? help"
	}
	if m.screen == kindNote {
		if isDailyNoteID(m.noteID()) {
			return "hjkl  tab link  [d ]d day  enter follow  s set  [ ] hist  / search  e edit  space …  esc back  ? help"
		}
		return "hjkl  tab link  enter follow  s set  [ ] hist  / search  e edit  space …  esc back  ? help"
	}
	return focusFooter(m) + "  " + panelFooter(m)
}

func focusFooter(m Model) string {
	if m.zoomed {
		return "ctrl-w = restore"
	}
	return "ctrl-hjkl panels"
}

func panelFooter(m Model) string {
	switch m.focus {
	case focusPreview:
		return "j/k scroll  h back  e edit  p close  ? help"
	default:
		p := m.p()
		if p.hasMarks() {
			return selectionFooterFor(m)
		}
		switch p.spec.Kind {
		case kindBoard:
			return appendActionFooter(m, "hjkl board  H/L card  s set  c new  v sel  enter  space …  / search  S save  ? help")
		case kindDate:
			return appendActionFooter(m, "jk dates  . gran  s set  c new  v sel  enter  space …  / search  S save  ? help")
		default:
			return appendActionFooter(m, "jk list  s set  c new  v sel  enter  space …  / search  S save  , config  ? help")
		}
	}
}

func selectionFooterFor(m Model) string {
	p := m.p()
	base := "v toggle  V range  esc clear  s set  x  space a  ? help"
	if p != nil && p.spec.Kind == kindBoard {
		base = "v toggle  V range  esc clear  s set  x  H/L  space a  ? help"
	}
	return appendActionFooter(m, base)
}

func appendActionFooter(m Model, base string) string {
	extra := viewActionFooter(m)
	if extra == "" {
		return base
	}
	return extra + "  " + base
}

func viewActionFooter(m Model) string {
	acts := m.paneActions()
	if len(acts) == 0 {
		return ""
	}
	var b strings.Builder
	for i, a := range acts {
		if i >= 4 {
			b.WriteString("  …")
			break
		}
		if i > 0 {
			b.WriteString("  ")
		}
		b.WriteString(a.Key)
		b.WriteByte(' ')
		b.WriteString(a.Label)
	}
	return b.String()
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
