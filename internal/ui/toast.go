package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	toastOK   = "ok"
	toastErr  = "err"
	toastWarn = "warn"
	toastInfo = "info"

	toastTicks      = 16
	chromeTickEvery = 120 * time.Millisecond
)

type chromeTickMsg struct{}

func (m *Model) flash(kind, text string) {
	text = trimToast(text)
	if text == "" {
		return
	}
	m.toastKind = kind
	m.toastText = text
	m.toastLeft = toastTicks
}

func trimToast(s string) string {
	if s == "" {
		return ""
	}
	// Keep a single line so the vantage bar never grows.
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			s = s[:i]
			break
		}
	}
	return s
}

func (m Model) chromeWanted() bool {
	if m.toastLeft > 0 {
		return true
	}
	if m.loading || m.previewLoading {
		return true
	}
	for _, p := range m.panes {
		if p != nil && p.loading {
			return true
		}
	}
	return false
}

// armChrome starts at most one spinner/toast tick. Update used to append a
// new Tick on every message while loading; onChromeTick also re-armed, so
// ticks doubled every 120ms and starved key handling.
func (m *Model) armChrome() tea.Cmd {
	if m.chromeArmed || !m.chromeWanted() {
		return nil
	}
	m.chromeArmed = true
	return tea.Tick(chromeTickEvery, func(time.Time) tea.Msg {
		return chromeTickMsg{}
	})
}

func (m Model) onChromeTick() (Model, tea.Cmd) {
	m.chromeArmed = false
	if m.chromeWanted() {
		m.spinFrame++
	}
	if m.toastLeft > 0 {
		m.toastLeft--
		if m.toastLeft == 0 {
			m.toastText = ""
			m.toastKind = ""
		}
	}
	return m, m.armChrome()
}
