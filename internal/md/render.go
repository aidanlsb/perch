package md

import (
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/aidanlsb/perch/internal/termesc"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
)

const (
	minWrapWidth    = 20
	maxGlamourBytes = 16 << 10
	maxGlamourRunes = 8 << 10
)

var (
	renderMu  sync.Mutex
	lastIn    string
	lastWidth int
	lastDark  bool
	lastOut   string
	bgPinned  bool
	bgDark    bool
	bgPinMu   sync.Mutex
)

// PinBackground records the terminal background for Markdown styling.
// Call this before tea.NewProgram so Render never queries the TTY (OSC 11
// deadlocks a Bubble Tea program that already owns stdin).
func PinBackground(dark bool) {
	bgPinMu.Lock()
	bgPinned = true
	bgDark = dark
	bgPinMu.Unlock()
	lipgloss.SetHasDarkBackground(dark)
}

func currentDark() bool {
	bgPinMu.Lock()
	pinned, dark := bgPinned, bgDark
	bgPinMu.Unlock()
	if pinned {
		return dark
	}
	// Do not call lipgloss.HasDarkBackground() here: it may OSC-query the
	// TTY and block forever once Bubble Tea is in raw mode.
	return true
}

// Render turns Markdown into ANSI for a terminal of the given width.
// Style follows the pinned terminal background so light terminals are not
// washed out. On failure or pathological input it returns wrapped plain
// text so the TUI still shows the note.
func Render(markdown string, width int) string {
	return renderStyled(markdown, width, currentDark())
}

func renderStyled(markdown string, width int, darkBackground bool) string {
	markdown = termesc.Plain(markdown)
	const maxPlain = 64 << 10
	if len(markdown) > maxPlain {
		markdown = markdown[:maxPlain]
	}
	if width < 1 {
		width = minWrapWidth
	} else if width < minWrapWidth {
		width = minWrapWidth
	}

	renderMu.Lock()
	defer renderMu.Unlock()
	if lastIn == markdown && lastWidth == width && lastDark == darkBackground {
		return lastOut
	}

	out := renderNow(markdown, width, darkBackground)
	lastIn, lastWidth, lastDark, lastOut = markdown, width, darkBackground, out
	return out
}

func renderNow(markdown string, width int, darkBackground bool) string {
	if markdownTooHeavy(markdown) {
		return wrapPlain(markdown, width)
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(markdownStyle(darkBackground)),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return wrapPlain(markdown, width)
	}
	out, err := r.Render(markdown)
	if err != nil {
		return wrapPlain(markdown, width)
	}
	return termesc.ForTUI(strings.TrimRight(out, "\n"))
}

func markdownTooHeavy(s string) bool {
	if len(s) > maxGlamourBytes {
		return true
	}
	if utf8.RuneCountInString(s) > maxGlamourRunes {
		return true
	}
	return false
}

func wrapPlain(s string, width int) string {
	if width < 1 {
		width = minWrapWidth
	}
	s = strings.ReplaceAll(s, "\t", "    ")
	var b strings.Builder
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		if line == "" {
			continue
		}
		runes := []rune(line)
		for len(runes) > width {
			b.WriteString(string(runes[:width]))
			b.WriteByte('\n')
			runes = runes[width:]
		}
		b.WriteString(string(runes))
	}
	return b.String()
}

func markdownStyle(darkBackground bool) ansi.StyleConfig {
	var s ansi.StyleConfig
	if darkBackground {
		s = styles.DarkStyleConfig
	} else {
		s = lightStyle()
	}
	return fitDocument(s)
}

// fitDocument drops Glamour's default 2-cell document margin and the extra
// blank block prefix/suffix so wrap width is the pane inner width.
func fitDocument(s ansi.StyleConfig) ansi.StyleConfig {
	zero := uint(0)
	s.Document.Margin = &zero
	s.Document.BlockPrefix = ""
	s.Document.BlockSuffix = ""
	return s
}

// lightStyle is Glamour's light theme with a few contrast fixes: the stock
// chroma block paints dark-on-dark, and the HR/image captions are too faint.
func lightStyle() ansi.StyleConfig {
	s := styles.LightStyleConfig
	hr := "242"
	s.HorizontalRule.Color = &hr
	img := "240"
	s.ImageText.Color = &img
	code := "236"
	s.CodeBlock.Color = &code
	if s.CodeBlock.Chroma != nil {
		chroma := *s.CodeBlock.Chroma
		bg := "#f4f4f5"
		chroma.Background.BackgroundColor = &bg
		comment := "#52525b"
		chroma.Comment.Color = &comment
		sub := "#52525b"
		chroma.GenericSubheading.Color = &sub
		s.CodeBlock.Chroma = &chroma
	}
	return s
}
