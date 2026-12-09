package ui

import (
	"strings"

	"github.com/aidanlsb/perch/internal/config"
	"github.com/charmbracelet/lipgloss"
)

// Built-in palette. [ui.theme] overlays these; empty keys keep the default.
const (
	defaultAccentLight = "#b45309"
	defaultAccentDark  = "172"
	defaultMutedLight  = "#3f3f46"
	defaultMutedDark   = "245"
	defaultDimLight    = "#52525b"
	defaultDimDark     = "240"
	defaultTextLight   = "#1c1917"
	defaultTextDark    = "252"
	defaultSelFgLight  = "#1c1917"
	defaultSelFgDark   = "255"
	defaultSelBgLight  = "#f5e6c8"
	defaultSelBgDark   = "237"
	defaultErrLight    = "#b91c1c"
	defaultErrDark     = "167"
	defaultOkLight     = "#166534"
	defaultOkDark      = "108"
	defaultWarnLight   = "#a16207"
	defaultWarnDark    = "178"
	defaultBorderLight = "#64748b"
	defaultBorderDark  = "238"
	defaultLinkFgLight = "#fffbeb"
	defaultLinkFgDark  = "0"
)

// Palette uses AdaptiveColor so the same styles stay readable on light and
// dark terminals. Light values are deep slate/ink (not washed-out gray) with
// a copper-gold accent; dark values keep a 256-color optic look.
var (
	colAccent = lipgloss.AdaptiveColor{Light: defaultAccentLight, Dark: defaultAccentDark}
	colMuted  = lipgloss.AdaptiveColor{Light: defaultMutedLight, Dark: defaultMutedDark}
	colDim    = lipgloss.AdaptiveColor{Light: defaultDimLight, Dark: defaultDimDark}
	colText   = lipgloss.AdaptiveColor{Light: defaultTextLight, Dark: defaultTextDark}
	colSelFg  = lipgloss.AdaptiveColor{Light: defaultSelFgLight, Dark: defaultSelFgDark}
	colSelBg  = lipgloss.AdaptiveColor{Light: defaultSelBgLight, Dark: defaultSelBgDark}
	colErr    = lipgloss.AdaptiveColor{Light: defaultErrLight, Dark: defaultErrDark}
	colOk     = lipgloss.AdaptiveColor{Light: defaultOkLight, Dark: defaultOkDark}
	colWarn   = lipgloss.AdaptiveColor{Light: defaultWarnLight, Dark: defaultWarnDark}
	colBorder = lipgloss.AdaptiveColor{Light: defaultBorderLight, Dark: defaultBorderDark}
	colLinkFg = lipgloss.AdaptiveColor{Light: defaultLinkFgLight, Dark: defaultLinkFgDark}
)

var (
	styleHeader        lipgloss.Style
	styleMuted         lipgloss.Style
	styleDim           lipgloss.Style
	styleErr           lipgloss.Style
	styleOk            lipgloss.Style
	styleWarn          lipgloss.Style
	styleKey           lipgloss.Style
	styleThumb         lipgloss.Style
	styleSectionTitle  lipgloss.Style
	styleNav           lipgloss.Style
	styleNavSel        lipgloss.Style
	styleRow           lipgloss.Style
	styleRowSel        lipgloss.Style
	styleRowIdle       lipgloss.Style
	styleColHead       lipgloss.Style
	styleBoardHead     lipgloss.Style
	styleBoardHeadIdle lipgloss.Style
	styleDateHead      lipgloss.Style
	styleFMKey         lipgloss.Style
	styleFMVal         lipgloss.Style
	styleLinkSel       lipgloss.Style
	styleLinkBad       lipgloss.Style
	styleStatus        lipgloss.Style
)

func init() {
	applyTheme(config.UI{})
}

func applyTheme(u config.UI) {
	accent := strings.TrimSpace(u.Theme.Accent)
	colAccent = adaptive(u.Theme.Light.Accent, u.Theme.Dark.Accent, accent, defaultAccentLight, defaultAccentDark)
	colMuted = adaptive(u.Theme.Light.Muted, u.Theme.Dark.Muted, "", defaultMutedLight, defaultMutedDark)
	colDim = adaptive(u.Theme.Light.Dim, u.Theme.Dark.Dim, "", defaultDimLight, defaultDimDark)
	colText = adaptive(u.Theme.Light.Text, u.Theme.Dark.Text, "", defaultTextLight, defaultTextDark)
	colSelFg = adaptive(u.Theme.Light.SelFg, u.Theme.Dark.SelFg, "", defaultSelFgLight, defaultSelFgDark)
	colSelBg = adaptive(u.Theme.Light.SelBg, u.Theme.Dark.SelBg, "", defaultSelBgLight, defaultSelBgDark)
	colErr = adaptive(u.Theme.Light.Err, u.Theme.Dark.Err, "", defaultErrLight, defaultErrDark)
	colOk = adaptive(u.Theme.Light.Ok, u.Theme.Dark.Ok, "", defaultOkLight, defaultOkDark)
	colWarn = adaptive(u.Theme.Light.Warn, u.Theme.Dark.Warn, "", defaultWarnLight, defaultWarnDark)
	colBorder = adaptive(u.Theme.Light.Border, u.Theme.Dark.Border, "", defaultBorderLight, defaultBorderDark)
	colLinkFg = adaptive(u.Theme.Light.LinkFg, u.Theme.Dark.LinkFg, "", defaultLinkFgLight, defaultLinkFgDark)
	rebuildStyles()
}

func adaptive(light, dark, both, defLight, defDark string) lipgloss.AdaptiveColor {
	l, d := defLight, defDark
	if both != "" {
		l, d = both, both
	}
	if light != "" {
		l = light
	}
	if dark != "" {
		d = dark
	}
	return lipgloss.AdaptiveColor{Light: l, Dark: d}
}

func rebuildStyles() {
	styleHeader = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleMuted = lipgloss.NewStyle().Foreground(colMuted)
	styleDim = lipgloss.NewStyle().Foreground(colDim)
	styleErr = lipgloss.NewStyle().Foreground(colErr)
	styleOk = lipgloss.NewStyle().Foreground(colOk)
	styleWarn = lipgloss.NewStyle().Foreground(colWarn)
	styleKey = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleThumb = lipgloss.NewStyle().Foreground(colAccent)
	styleSectionTitle = lipgloss.NewStyle().Foreground(colDim).Bold(true).PaddingLeft(1)
	styleNav = lipgloss.NewStyle().PaddingLeft(1).Foreground(colText)
	styleNavSel = lipgloss.NewStyle().PaddingLeft(1).Foreground(colAccent).Background(colSelBg).Bold(true)
	styleRow = lipgloss.NewStyle().Foreground(colText)
	styleRowSel = lipgloss.NewStyle().Foreground(colSelFg).Background(colSelBg).Bold(true)
	styleRowIdle = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleColHead = lipgloss.NewStyle().Foreground(colMuted).Bold(true)
	styleBoardHead = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleBoardHeadIdle = lipgloss.NewStyle().Foreground(colMuted).Bold(true)
	styleDateHead = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleFMKey = lipgloss.NewStyle().Foreground(colMuted)
	styleFMVal = lipgloss.NewStyle().Foreground(colText)
	styleLinkSel = lipgloss.NewStyle().Foreground(colLinkFg).Background(colAccent).Bold(true)
	styleLinkBad = lipgloss.NewStyle().Foreground(colWarn)
	styleStatus = lipgloss.NewStyle().Foreground(colMuted)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
