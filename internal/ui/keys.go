package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	{"global", "ctrl+c", "quit (always, even while a request is pending)"},
	{"global", "q", "quit (browse / home / note; Space q is still queries)"},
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
	{"browse", "H / L", "move board card(s) to previous / next column"},
	{"browse", "space t", "type picker (schema types)"},
	{"browse", "space d", "daily-note date picker"},
	{"browse", "space q", "saved query picker"},
	{"browse", "space v / space l", "views and layouts picker"},
	{"browse", "ctrl-p / space f", "fuzzy notes picker"},
	{"browse", "space s", "full-text content search"},
	{"browse", "space a", "actions (this view, then add trait / set field / capture / move / delete)"},
	{"browse", "space a a", "add a trait to the cursor object"},
	{"browse", "space a s", "set a field on the cursor object"},
	{"browse", "space n", "new object (pinned types, n type picker)"},
	{"browse", "space S", "schema (add/rename type, field, trait)"},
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
	{"browse", "space", "leader (t/d/q/v/l/f/s/a/n/S/, / space)"},
	{"browse", "esc", "clear selection / search / close overlay / cancel leader"},

	{"leader", "space h", "home"},
	{"leader", "space t", "type picker"},
	{"leader", "space d", "daily-note date picker"},
	{"leader", "space q", "saved query picker"},
	{"leader", "space v / space l", "views and layouts"},
	{"leader", "space f", "notes picker"},
	{"leader", "space s", "full-text content search"},
	{"leader", "space a", "view actions"},
	{"leader", "space n", "new object"},
	{"leader", "space S", "schema"},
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
	{"note", "space a", "view actions"},
	{"note", "space n", "new object"},
	{"note", "space S", "schema"},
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
	{"daily", "H/L or [ / ]", "previous / next month"},
	{"daily", "t", "today"},
	{"daily", "tab", "type a date (ISO, today, +3d, monday)"},
	{"daily", "enter", "confirm date"},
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
	{"home", "a", "actions"},
	{"home", "space n", "new object"},
	{"home", "space S", "schema"},
	{"home", ",", "edit config"},
	{"home", "space h / gh", "home"},
	{"home", "[ / ]", "back / forward"},
	{"mutate", "ctrl-d", "unset optional field"},

	{"new", "n", "type picker"},
	{"new", "pinned keys", "create that type (from [create.keys])"},
	{"new", "esc", "close"},

	{"schema", "T / f / A", "new type, add field, add trait type"},
	{"schema", "r / F", "rename type / field"},
	{"schema", "esc", "close"},

	{"create", "tab / shift-tab", "next / previous field"},
	{"create", "j/k", "move when not editing"},
	{"create", "enter", "edit the focused field"},
	{"create", "ctrl+s", "submit"},
	{"create", "esc", "cancel (confirms if anything was entered)"},
}

func footerKeys(m Model) string {
	return packFooter(footerParts(m), m.width)
}

func footerParts(m Model) []string {
	if m.pending == "space" {
		return []string{"space menu", "h home", "n new", "S schema", "a actions", "v/l views", "t types", "q queries", "d daily", "f notes", "s search", ", config", "esc cancel"}
	}
	switch m.overlay {
	case overlayHelp:
		return []string{"j/k scroll", "q / esc close"}
	case overlaySearch:
		return []string{"enter keep", "n/N next", "esc clear"}
	case overlayPicker:
		if m.pickerKind == pickerNav {
			return []string{"j/k", "enter", "esc"}
		}
		if m.pickerKind == pickerActions {
			return []string{"j/k", "a trait", "s set", "enter", "esc"}
		}
		if m.mut.optional && (m.pickerKind == pickerValues || m.pickerKind == pickerRefs) {
			return []string{"j/k", "enter", "ctrl-d unset", "esc"}
		}
		return []string{"j/k", "enter", "e edit", "esc"}
	case overlayDate:
		parts := []string{"h/l day", "j/k week", "H/L month", "t today", "tab type", "enter"}
		if (m.datePurpose == "value" || m.datePurpose == "input" || m.datePurpose == "form") && m.mut.optional {
			parts = append(parts, "ctrl-d unset")
		}
		return append(parts, "esc")
	case overlayRQL:
		return []string{"enter run", "esc"}
	case overlayArgs:
		return []string{"enter next", "esc back"}
	case overlaySave:
		return []string{"enter write", "esc"}
	case overlayPrompt:
		return []string{"enter confirm", "esc cancel"}
	case overlayConfirm:
		if m.mut.resultOnly {
			return []string{"enter / esc"}
		}
		return []string{"enter apply", "esc cancel"}
	case overlayWhich:
		if m.which == whichNew {
			return []string{"n picker", "pinned", "esc"}
		}
		return []string{"T/f/A add", "r/F rename", "esc"}
	case overlayForm:
		return []string{"j/k field", "enter edit", "ctrl+s submit", "esc"}
	}
	if m.screen == kindHome {
		return []string{"h/l", "jk", "enter", "d today", "f find", "s search", ": rql", "space n", "a actions", "? help"}
	}
	if m.screen == kindNote {
		parts := []string{"hjkl", "tab link", "enter follow"}
		if isDailyNoteID(m.noteID()) {
			parts = append(parts, "[d ]d day")
		}
		return append(parts, "s set", "e edit", "[ ] hist", "space …", "esc back", "? help")
	}
	return append(focusFooterParts(m), panelFooterParts(m)...)
}

func focusFooterParts(m Model) []string {
	if m.zoomed {
		return []string{"ctrl-w = restore"}
	}
	if len(m.panes) > 1 || m.previewOn {
		return []string{"ctrl-hjkl panels"}
	}
	return nil
}

func panelFooterParts(m Model) []string {
	if m.focus == focusPreview {
		return []string{"j/k scroll", "h back", "e edit", "p close", "? help"}
	}
	p := m.p()
	var parts []string
	parts = append(parts, viewActionParts(m)...)
	if p.hasMarks() {
		parts = append(parts, "v toggle", "V range", "esc clear", "s set", "x")
		if p.spec.Kind == kindBoard {
			parts = append(parts, "H/L")
		}
		return append(parts, "space a", "? help")
	}
	switch p.spec.Kind {
	case kindBoard:
		parts = append(parts, "hjkl board", "H/L card", "enter", "v sel", "s set", "space n", "? help")
	case kindDate:
		parts = append(parts, "jk dates", ". gran", "enter", "v sel", "s set", "space n", "? help")
	default:
		parts = append(parts, "jk list", "enter", "v sel", "s set", "space n", "? help")
	}
	return parts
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
