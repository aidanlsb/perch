package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/aidanlsb/perch/internal/dateparse"
)

type datePicker struct {
	today    time.Time
	cursor   time.Time
	mark     time.Time // default / current value; zero if none
	typed    string
	typing   bool
	prompt   string
	format   string
	err      string
	optional bool
}

func newDatePicker(today, cursor, mark time.Time, prompt, format string) datePicker {
	today = truncateDay(today)
	if cursor.IsZero() {
		cursor = today
	} else {
		cursor = truncateDay(cursor)
	}
	if !mark.IsZero() {
		mark = truncateDay(mark)
	}
	return datePicker{
		today:  today,
		cursor: cursor,
		mark:   mark,
		prompt: prompt,
		format: format,
	}
}

func truncateDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (p datePicker) output() string {
	return dateparse.Format(p.cursor, p.format)
}

func (p *datePicker) shiftDays(n int) {
	p.typed = ""
	p.typing = false
	p.err = ""
	p.cursor = p.cursor.AddDate(0, 0, n)
}

func (p *datePicker) shiftMonths(n int) {
	p.typed = ""
	p.typing = false
	p.err = ""
	p.cursor = dateparse.AddMonths(p.cursor, n)
}

func (p *datePicker) jumpToday() {
	p.typed = ""
	p.typing = false
	p.err = ""
	p.cursor = p.today
}

func (p *datePicker) liveParse() {
	s := strings.TrimSpace(p.typed)
	if s == "" {
		p.err = ""
		return
	}
	t, err := dateparse.Parse(s, p.today)
	if err != nil {
		p.err = err.Error()
		return
	}
	p.err = ""
	p.cursor = t
}

func datePickerNavKey(key string) bool {
	switch key {
	case "h", "l", "j", "k", "left", "right", "up", "down",
		"H", "L", "[", "]", "t", "enter", "esc", "q":
		return true
	}
	return false
}

// handle applies a key. confirmed/cancelled are mutually exclusive.
func (p *datePicker) handle(key, text string) (confirmed, cancelled bool) {
	if p.typing {
		switch key {
		case "esc":
			if p.typed != "" {
				p.typed = ""
				p.err = ""
				p.typing = false
				return false, false
			}
			return false, true
		case "enter":
			return p.confirm()
		case "tab":
			p.typing = false
			return false, false
		case "backspace":
			p.typed = dropLastRune(p.typed)
			if p.typed == "" {
				p.typing = false
			}
			p.liveParse()
			return false, false
		}
		if text != "" {
			p.typed += text
			p.liveParse()
		}
		return false, false
	}

	switch key {
	case "esc", "q":
		return false, true
	case "enter":
		return p.confirm()
	case "tab":
		p.typing = true
		return false, false
	case "h", "left":
		p.shiftDays(-1)
	case "l", "right":
		p.shiftDays(1)
	case "k", "up":
		p.shiftDays(-7)
	case "j", "down":
		p.shiftDays(7)
	case "H", "[":
		p.shiftMonths(-1)
	case "L", "]":
		p.shiftMonths(1)
	case "t":
		p.jumpToday()
	case "backspace":
		return false, false
	default:
		if text != "" && startsDateEntry(text) {
			p.typing = true
			p.typed += text
			p.liveParse()
		}
	}
	return false, false
}

func startsDateEntry(text string) bool {
	if text == "" {
		return false
	}
	r := []rune(text)[0]
	if unicode.IsDigit(r) || r == '+' || r == '-' {
		return true
	}
	return false
}

func (p *datePicker) confirm() (bool, bool) {
	s := strings.TrimSpace(p.typed)
	if s == "" {
		p.err = ""
		return true, false
	}
	t, err := dateparse.Parse(s, p.today)
	if err != nil {
		p.err = err.Error()
		p.typing = true
		return false, false
	}
	p.cursor = t
	p.err = ""
	return true, false
}

func (p datePicker) view(g glyphSet, width int) string {
	if width < 22 {
		width = 22
	}
	cur := p.cursor
	var b strings.Builder
	weekday := cur.Format("Monday")
	iso := cur.Format(dateparse.ISO)
	b.WriteString(styleHeader.Render(g.Cursor+" ") + weekday + "  " + iso + "\n")
	b.WriteString(styleDim.Render(cur.Format("January 2006")) + "\n")
	b.WriteString(styleMuted.Render("Su Mo Tu We Th Fr Sa") + "\n")
	first := time.Date(cur.Year(), cur.Month(), 1, 0, 0, 0, 0, time.UTC)
	startPad := int(first.Weekday())
	days := time.Date(cur.Year(), cur.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	col := 0
	for i := 0; i < startPad; i++ {
		b.WriteString("   ")
		col++
	}
	for d := 1; d <= days; d++ {
		day := time.Date(cur.Year(), cur.Month(), d, 0, 0, 0, 0, time.UTC)
		label := fmt.Sprintf("%2d", d)
		switch {
		case sameDay(day, cur):
			label = styleRowSel.Render(label)
		case sameDay(day, p.today):
			label = styleOk.Render(label)
		case !p.mark.IsZero() && sameDay(day, p.mark) && !sameDay(day, p.today):
			label = styleHeader.Render(label)
		}
		b.WriteString(label)
		col++
		if col == 7 {
			b.WriteByte('\n')
			col = 0
		} else {
			b.WriteByte(' ')
		}
	}
	if col != 0 {
		b.WriteByte('\n')
	}

	typed := p.typed
	if p.typing {
		typed += g.Thumb
	} else if typed == "" {
		typed = styleDim.Render("YYYY-MM-DD  today  +3d  monday")
	}
	b.WriteString(styleMuted.Render("type  ") + typed + "\n")
	switch {
	case p.err != "":
		b.WriteString(styleErr.Render(p.err) + "\n")
	case strings.TrimSpace(p.typed) != "":
		b.WriteString(styleOk.Render("→ "+iso) + "\n")
	default:
		legend := "today " + p.today.Format(dateparse.ISO)
		if !p.mark.IsZero() && !sameDay(p.mark, p.today) {
			legend += "  marked " + p.mark.Format(dateparse.ISO)
		}
		b.WriteString(styleDim.Render(legend) + "\n")
	}
	b.WriteString(styleDim.Render("h/l day  j/k week  H/L month  t today  tab type  enter"))
	_ = width
	return strings.TrimRight(b.String(), "\n")
}
