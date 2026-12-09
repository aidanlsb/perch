package config

import (
	"fmt"
	"strings"
	"time"
)

const (
	DensityCompact         = "compact"
	DensityComfortable     = "comfortable"
	DefaultPollInterval    = time.Second
	DefaultRefreshDebounce = 300 * time.Millisecond
	DefaultMaxPollBackoff  = 30 * time.Second
	DefaultPollTimeout     = 3 * time.Second
)

// UI is the [ui] table. Empty omit_types lists every schema type, including
// builtins. Names listed here are hidden from Home, type pickers, prefetch,
// and perch <type> resolution. Perch does not omit any type on its own.
// Limit is the query page size ([ui] limit). 0 means Perch's built-in 500.
// A view or panel may set limit to override. Negative is an error.
// Corpus prefetch keeps its own page size.
//
// Theme, density, and poll keys are optional; unset keys use the documented
// defaults in examples/config.toml (the same values as styles.go / live.go).
type UI struct {
	OmitTypes       []string `toml:"omit_types" json:"omit_types,omitempty"`
	Limit           int      `toml:"limit" json:"limit,omitempty"`
	Density         string   `toml:"density" json:"density,omitempty"`
	PollInterval    string   `toml:"poll_interval" json:"poll_interval,omitempty"`
	RefreshDebounce string   `toml:"refresh_debounce" json:"refresh_debounce,omitempty"`
	MaxPollBackoff  string   `toml:"max_poll_backoff" json:"max_poll_backoff,omitempty"`
	PollTimeout     string   `toml:"poll_timeout" json:"poll_timeout,omitempty"`
	Theme           Theme    `toml:"theme" json:"theme,omitempty"`

	poll     time.Duration
	debounce time.Duration
	backoff  time.Duration
	timeout  time.Duration
}

// Theme is [ui.theme]. Accent is an optional shortcut for both light and dark
// when those accents are unset. Light and Dark overlay the built-in palette.
type Theme struct {
	Accent string  `toml:"accent" json:"accent,omitempty"`
	Light  Palette `toml:"light" json:"light,omitempty"`
	Dark   Palette `toml:"dark" json:"dark,omitempty"`
}

// Palette is one terminal mode. Empty strings keep the built-in default.
// Values are hex (#rrggbb) or a 256-color index.
type Palette struct {
	Accent string `toml:"accent" json:"accent,omitempty"`
	Muted  string `toml:"muted" json:"muted,omitempty"`
	Dim    string `toml:"dim" json:"dim,omitempty"`
	Text   string `toml:"text" json:"text,omitempty"`
	SelFg  string `toml:"sel_fg" json:"sel_fg,omitempty"`
	SelBg  string `toml:"sel_bg" json:"sel_bg,omitempty"`
	Err    string `toml:"err" json:"err,omitempty"`
	Ok     string `toml:"ok" json:"ok,omitempty"`
	Warn   string `toml:"warn" json:"warn,omitempty"`
	Border string `toml:"border" json:"border,omitempty"`
	LinkFg string `toml:"link_fg" json:"link_fg,omitempty"`
}

func (u UI) normalize() (UI, error) {
	if u.Limit < 0 {
		return u, fmt.Errorf("limit must be >= 0")
	}
	u.OmitTypes = trimColumnNames(u.OmitTypes)
	if len(u.OmitTypes) > 0 {
		seen := make(map[string]struct{}, len(u.OmitTypes))
		out := make([]string, 0, len(u.OmitTypes))
		for _, n := range u.OmitTypes {
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = struct{}{}
			out = append(out, n)
		}
		u.OmitTypes = out
	}

	d := strings.ToLower(strings.TrimSpace(u.Density))
	switch d {
	case "", DensityCompact, "default":
		u.Density = DensityCompact
	case DensityComfortable:
		u.Density = DensityComfortable
	default:
		return u, fmt.Errorf("unknown density %q (compact, comfortable)", u.Density)
	}

	var err error
	u.poll, err = parseUIDuration(u.PollInterval, DefaultPollInterval, "poll_interval")
	if err != nil {
		return u, err
	}
	u.debounce, err = parseUIDuration(u.RefreshDebounce, DefaultRefreshDebounce, "refresh_debounce")
	if err != nil {
		return u, err
	}
	u.backoff, err = parseUIDuration(u.MaxPollBackoff, DefaultMaxPollBackoff, "max_poll_backoff")
	if err != nil {
		return u, err
	}
	u.timeout, err = parseUIDuration(u.PollTimeout, DefaultPollTimeout, "poll_timeout")
	if err != nil {
		return u, err
	}

	u.Theme.Accent = strings.TrimSpace(u.Theme.Accent)
	u.Theme.Light = u.Theme.Light.normalize()
	u.Theme.Dark = u.Theme.Dark.normalize()
	if err := colorValue(u.Theme.Accent).validColor("theme.accent"); err != nil {
		return u, err
	}
	if err := u.Theme.Light.validate("theme.light"); err != nil {
		return u, err
	}
	if err := u.Theme.Dark.validate("theme.dark"); err != nil {
		return u, err
	}
	return u, nil
}

func parseUIDuration(s string, fallback time.Duration, name string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q", name, s)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s must be positive", name)
	}
	return d, nil
}

func (p Palette) normalize() Palette {
	p.Accent = strings.TrimSpace(p.Accent)
	p.Muted = strings.TrimSpace(p.Muted)
	p.Dim = strings.TrimSpace(p.Dim)
	p.Text = strings.TrimSpace(p.Text)
	p.SelFg = strings.TrimSpace(p.SelFg)
	p.SelBg = strings.TrimSpace(p.SelBg)
	p.Err = strings.TrimSpace(p.Err)
	p.Ok = strings.TrimSpace(p.Ok)
	p.Warn = strings.TrimSpace(p.Warn)
	p.Border = strings.TrimSpace(p.Border)
	p.LinkFg = strings.TrimSpace(p.LinkFg)
	return p
}

func (p Palette) validate(prefix string) error {
	for _, item := range []struct {
		name, val string
	}{
		{"accent", p.Accent},
		{"muted", p.Muted},
		{"dim", p.Dim},
		{"text", p.Text},
		{"sel_fg", p.SelFg},
		{"sel_bg", p.SelBg},
		{"err", p.Err},
		{"ok", p.Ok},
		{"warn", p.Warn},
		{"border", p.Border},
		{"link_fg", p.LinkFg},
	} {
		if err := (colorValue(item.val)).validColor(prefix + "." + item.name); err != nil {
			return err
		}
	}
	return nil
}

type colorValue string

func (c colorValue) validColor(name string) error {
	s := string(c)
	if s == "" {
		return nil
	}
	if strings.ContainsAny(s, " \t") {
		return fmt.Errorf("%s %q is not a color", name, s)
	}
	return nil
}

func (u UI) Poll() time.Duration {
	if u.poll > 0 {
		return u.poll
	}
	return DefaultPollInterval
}

func (u UI) Debounce() time.Duration {
	if u.debounce > 0 {
		return u.debounce
	}
	return DefaultRefreshDebounce
}

func (u UI) Backoff() time.Duration {
	if u.backoff > 0 {
		return u.backoff
	}
	return DefaultMaxPollBackoff
}

func (u UI) Timeout() time.Duration {
	if u.timeout > 0 {
		return u.timeout
	}
	return DefaultPollTimeout
}

func (u UI) RowStride() int {
	if u.Density == DensityComfortable {
		return 2
	}
	return 1
}

// OmitsType reports whether name is in [ui] omit_types.
func (f *File) OmitsType(name string) bool {
	if f == nil {
		return false
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, n := range f.UI.OmitTypes {
		if n == name {
			return true
		}
	}
	return false
}

// FilterTypes drops names listed in [ui] omit_types. Order is preserved.
func (f *File) FilterTypes(names []string) []string {
	if f == nil || len(f.UI.OmitTypes) == 0 {
		return names
	}
	skip := make(map[string]struct{}, len(f.UI.OmitTypes))
	for _, n := range f.UI.OmitTypes {
		skip[n] = struct{}{}
	}
	out := make([]string, 0, len(names))
	for _, n := range names {
		if _, ok := skip[n]; ok {
			continue
		}
		out = append(out, n)
	}
	return out
}
