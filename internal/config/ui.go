package config

import "strings"

// UI is the [ui] table. Empty omit_types lists every schema type, including
// builtins. Names listed here are hidden from Home, type pickers, prefetch,
// and perch <type> resolution. Perch does not omit any type on its own.
type UI struct {
	OmitTypes []string `toml:"omit_types" json:"omit_types,omitempty"`
}

func (u UI) normalize() (UI, error) {
	u.OmitTypes = trimColumnNames(u.OmitTypes)
	if len(u.OmitTypes) == 0 {
		return u, nil
	}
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
	return u, nil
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
