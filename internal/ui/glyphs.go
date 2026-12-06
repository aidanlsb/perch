package ui

import (
	"os"
	"strings"
)

type glyphSet struct {
	Brand    string
	Crumb    string
	Sight    string
	Live     string
	Cursor   string
	Mark     string
	Card     string
	UL, UR   string
	LL, LR   string
	H, V     string
	Thumb    string
	Track    string
	Dot      string
	Ellipsis string
	Spin     []string
}

var unicodeGlyphs = glyphSet{
	Brand:    "◈ perch",
	Crumb:    " › ",
	Sight:    "⟵",
	Live:     "◉",
	Cursor:   "▸",
	Mark:     "┃",
	Card:     "▌",
	UL:       "╭",
	UR:       "╮",
	LL:       "╰",
	LR:       "╯",
	H:        "─",
	V:        "│",
	Thumb:    "█",
	Track:    "│",
	Dot:      "·",
	Ellipsis: "…",
	Spin:     []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
}

var asciiGlyphs = glyphSet{
	Brand:    "* perch",
	Crumb:    " > ",
	Sight:    "<-",
	Live:     "*",
	Cursor:   ">",
	Mark:     "|",
	Card:     "|",
	UL:       "+",
	UR:       "+",
	LL:       "+",
	LR:       "+",
	H:        "-",
	V:        "|",
	Thumb:    "#",
	Track:    "|",
	Dot:      ".",
	Ellipsis: "...",
	Spin:     []string{"|", "/", "-", "\\"},
}

// Legacy names used by tests that assert on the default (unicode) chrome.
const (
	crumbSep    = " › "
	sightArrow  = "⟵"
	liveMark    = "◉"
	brandMark   = "◈ perch"
	thumbGlyph  = "█"
	trackGlyph  = "│"
	cursorGlyph = "▸"
	markGlyph   = "┃"
)

func (m Model) g() glyphSet {
	if m.ascii {
		return asciiGlyphs
	}
	return unicodeGlyphs
}

func (m Model) spinGlyph() string {
	g := m.g()
	if len(g.Spin) == 0 {
		return g.Dot
	}
	i := m.spinFrame % len(g.Spin)
	if i < 0 {
		i = 0
	}
	return g.Spin[i]
}

func envTruthy(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func resolveASCII(opt bool, cfgASCII bool) bool {
	if opt || envTruthy("PERCH_ASCII") {
		return true
	}
	return cfgASCII
}
