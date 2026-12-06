package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const dailyLayout = "2006-01-02"

func (m Model) openDatePicker() (Model, tea.Cmd) {
	m.markFromNav()
	m.overlay = overlayDate
	m.datePurpose = "daily"
	today := m.todayTime()
	m.datePick = newDatePicker(today, today, time.Time{}, "daily", "")
	m.dateCur = m.datePick.output()
	m.status = "daily " + m.dateCur
	return m, nil
}

func (m Model) todayID() string {
	if m.daily != nil {
		if id := strings.TrimSpace(m.daily.TodayID); isDailyNoteID(id) {
			return id
		}
	}
	return time.Now().Format(dailyLayout)
}

func (m Model) keysDate(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if key == "ctrl+s" && m.creatingForm() {
		if m.datePurpose == "form" || m.datePurpose == "value" {
			m, cmd := m.commitFormField(m.dateCur)
			if cmd != nil {
				return m, cmd
			}
			if m.form.err != "" {
				return m, nil
			}
		}
		return m.submitCreateForm()
	}
	if key == "ctrl+d" {
		if (m.datePurpose == "value" || m.datePurpose == "form") && m.mut.optional {
			if m.creatingForm() {
				return m.commitFormField("")
			}
			return m.applyUnset()
		}
		if m.datePurpose == "input" && m.mut.optional {
			return m.commitActionInput("")
		}
		return m, nil
	}
	text := typedText(msg)
	if !m.datePick.typing && datePickerNavKey(key) {
		text = ""
	}
	if m.datePick.today.IsZero() {
		m.syncDatePickFromCur()
	}
	ok, cancel := m.datePick.handle(key, text)
	m.dateCur = m.datePick.output()
	switch {
	case cancel:
		return m.dateEscape()
	case ok:
		switch m.datePurpose {
		case "value":
			return m.commitValue(m.dateCur)
		case "input":
			return m.commitActionInput(m.dateCur)
		case "form":
			return m.commitFormField(m.dateCur)
		default:
			return m.openDailyDate(m.dateCur)
		}
	}
	switch m.datePurpose {
	case "value", "form":
		m.status = "date " + m.dateCur
	case "input":
		m.status = m.mut.promptLabel + " " + m.dateCur
	default:
		m.status = "daily " + m.dateCur
	}
	if m.datePick.err != "" {
		m.status = m.datePick.err
	}
	return m, nil
}

func (m *Model) syncDatePickFromCur() {
	today := m.todayTime()
	cur := today
	if t, ok := parseDailyID(m.dateCur); ok {
		cur = t
	}
	prompt := "daily"
	switch m.datePurpose {
	case "value":
		prompt = "date"
	case "input":
		prompt = m.mut.promptLabel
	}
	m.datePick = newDatePicker(today, cur, time.Time{}, prompt, "")
	m.datePick.optional = m.mut.optional
}

func (m Model) openDailyDate(date string) (Model, tea.Cmd) {
	date = strings.TrimSpace(date)
	if !isDailyNoteID(date) {
		m.status = "invalid date"
		m.overlay = overlayNone
		return m, nil
	}
	m.overlay = overlayNone
	m.loading = true
	m.status = "daily " + date + "…"
	gen := m.nextGen()
	return m, fetchDate(m.client, gen, date)
}

func (m Model) openDailyShift(days int) (Model, tea.Cmd) {
	cur, ok := parseDailyID(m.noteID())
	if !ok {
		m.status = "not a daily note"
		return m, nil
	}
	return m.openDailyDate(cur.AddDate(0, 0, days).Format(dailyLayout))
}

func (m Model) onDate(msg dateMsg) (Model, tea.Cmd) {
	if msg.gen != m.gen {
		return m, nil
	}
	m.loading = false
	if msg.err != nil {
		m.errMsg = msg.err.Error()
		return m, nil
	}
	if msg.result == nil {
		m.status = "no daily note for " + msg.date
		return m, nil
	}
	if !msg.result.DailyExists || strings.TrimSpace(msg.result.DailyNoteID) == "" {
		date := msg.result.Date
		if date == "" {
			date = msg.date
		}
		m.loading = true
		m.status = "daily " + date + "…"
		return m, fetchEnsureDaily(m.client, m.gen, date)
	}
	m.status = "daily " + msg.result.Date
	return m.openNote(msg.result.DailyNoteID)
}

func (m Model) onDailyNote(msg dailyNoteMsg) (Model, tea.Cmd) {
	if msg.gen != 0 && msg.gen != m.gen {
		return m, nil
	}
	m.loading = false
	if msg.err != nil {
		m.errMsg = msg.err.Error()
		return m, nil
	}
	if msg.result == nil {
		m.status = "no daily note for " + msg.date
		return m, nil
	}
	id := strings.TrimSpace(msg.result.ID)
	if id == "" {
		id = strings.TrimSpace(msg.result.Date)
	}
	if id == "" {
		id = msg.date
	}
	m.status = "daily " + id
	return m.openNote(id)
}

func isDailyNoteID(id string) bool {
	_, ok := parseDailyID(id)
	return ok
}

func parseDailyID(id string) (time.Time, bool) {
	id = strings.TrimSpace(id)
	if len(id) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse(dailyLayout, id)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
