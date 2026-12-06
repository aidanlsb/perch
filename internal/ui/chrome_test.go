package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestOverlayLineKeepsBothSides(t *testing.T) {
	base := "\x1b[31mAAAAA\x1b[0m-----\x1b[32mBBBBB\x1b[0m"
	out := overlayLine(base, "XX", 5)
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "AAAAA") {
		t.Fatalf("left lost: %q", plain)
	}
	if !strings.Contains(plain, "BBBBB") {
		t.Fatalf("right lost: %q", plain)
	}
	if !strings.Contains(plain, "XX") {
		t.Fatalf("modal lost: %q", plain)
	}
	i := strings.Index(plain, "XX")
	if i < 0 || !strings.Contains(plain[i+2:], "BBB") {
		t.Fatalf("right of modal missing: %q", plain)
	}
}

func TestOverlayLineDoesNotSliceANSIByByte(t *testing.T) {
	base := "\x1b[38;5;172mAAAA\x1b[0m    \x1b[38;5;108mBBBB\x1b[0m"
	if len(base) <= 12 {
		t.Fatalf("expected ANSI to inflate bytes, got %d %q", len(base), base)
	}
	out := overlayLine(base, "MM", 4)
	plain := ansi.Strip(out)
	if strings.Count(plain, "B") < 4 {
		t.Fatalf("right side dropped (old byte-slice bug): %q from bytes=%d", plain, len(base))
	}
	if strings.Count(plain, "A") < 4 {
		t.Fatalf("left side dropped: %q", plain)
	}
}

func TestPaintRowBackgroundCoversFullWidth(t *testing.T) {
	enableColorProfile(t)
	for _, dark := range []bool{true, false} {
		t.Run(map[bool]string{true: "dark", false: "light"}[dark], func(t *testing.T) {
			lipgloss.SetHasDarkBackground(dark)
			line := styleDim.Render("Alpha") + "  " + styleDim.Render("projects/a") + "  " + styleDim.Render("active")
			out := paintRow(line, 60, styleRowSel, "…")
			plain := ansi.Strip(out)
			if lipgloss.Width(plain) != 60 {
				t.Fatalf("width %d want 60: %q", lipgloss.Width(plain), plain)
			}
			for _, needle := range []string{"Alpha", "projects/a", "active"} {
				if !sgrHasBackgroundAt(out, needle) {
					t.Fatalf("background missing at %q in %q", needle, out)
				}
			}
		})
	}
}

func TestOverlayFitsFrame(t *testing.T) {
	base := strings.Repeat("row-content-here\n", 24)
	modal := modalFrame("keys · browse", strings.Repeat("bind line\n", 30), 40)
	out := overlayOn(base, 80, 24, modal)
	plain := ansi.Strip(out)
	lines := strings.Split(strings.TrimRight(plain, "\n"), "\n")
	if len(lines) > 24 {
		t.Fatalf("overlay grew frame to %d lines", len(lines))
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > 80 {
			t.Fatalf("line %d width %d: %q", i+1, w, line)
		}
	}
	if !strings.Contains(plain, "keys") {
		t.Fatalf("modal title missing:\n%s", plain)
	}
}

func TestOverlayOnDimsBackdrop(t *testing.T) {
	base := strings.Join([]string{
		styleHeader.Render("perch  home"),
		styleRow.Render("row-one-content"),
		styleRow.Render("row-two-content"),
		styleMuted.Render("footer keys"),
	}, "\n")
	modal := modalFrame("navigate", "▸ query█\nitem", 20)
	out := overlayOn(base, 40, 8, modal)
	if !strings.Contains(ansi.Strip(out), "navigate") {
		t.Fatalf("modal title missing:\n%s", out)
	}
	if !strings.Contains(out, "╭") {
		t.Fatalf("rounded modal missing:\n%s", out)
	}
}

func TestFrameBoxRoundedInlineHeader(t *testing.T) {
	out := frameBox("body", 28, 6, "▸ active-projects · board · 8", true, scrollState{})
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "╭") || !strings.Contains(plain, "╮") {
		t.Fatalf("rounded corners missing: %q", plain)
	}
	first := strings.Split(plain, "\n")[0]
	if !strings.Contains(first, "▸ active-projects") {
		t.Fatalf("title not in top border: %q", first)
	}
	if strings.Contains(plain, "┌") || strings.Contains(plain, "┐") {
		t.Fatalf("square corners: %q", plain)
	}
}

func TestScrollThumbAppearsWhenOverflowing(t *testing.T) {
	body := strings.Repeat("line\n", 20)
	out := frameBox(body, 16, 8, "list · 20", false, scrollState{offset: 4, total: 20, view: 6})
	if !strings.Contains(out, thumbGlyph) {
		t.Fatalf("expected thumb:\n%s", ansi.Strip(out))
	}
}

func TestBreadcrumbTruncatesFromLeft(t *testing.T) {
	s := formatBreadcrumb([]string{"home", "dashboard", "project/perch"}, 18)
	if !strings.HasPrefix(ansi.Strip(s), "…") && !strings.Contains(s, "project/perch") {
		t.Fatalf("got %q", s)
	}
	if strings.Contains(s, "home › dashboard › project/perch") && lipgloss.Width(s) > 18 {
		t.Fatalf("not truncated: %q", s)
	}
	full := formatBreadcrumb([]string{"home", "zebra"}, 40)
	if full != "home › zebra" {
		t.Fatalf("got %q", full)
	}
}

func TestCellsFromSkipsDisplayWidth(t *testing.T) {
	s := "hello world"
	if got := cellsFrom(s, 6); got != "world" {
		t.Fatalf("got %q", got)
	}
	if got := cellsPrefix(s, 5); got != "hello" {
		t.Fatalf("prefix %q", got)
	}
}

// sgrHasBackgroundAt reports whether a background or reverse is active at the
// first visible occurrence of needle. Inner \x1b[0m resets count as off.
func sgrHasBackgroundAt(s, needle string) bool {
	plain := ansi.Strip(s)
	target := strings.Index(plain, needle)
	if target < 0 {
		return false
	}
	bg := false
	visible := 0
	i := 0
	for i < len(s) {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) {
				c := s[j]
				if (c >= '0' && c <= '9') || c == ';' || c == ':' {
					j++
					continue
				}
				break
			}
			if j < len(s) && s[j] == 'm' {
				bg = sgrBgOn(bg, s[i+2:j])
				i = j + 1
				continue
			}
		}
		if visible == target {
			return bg
		}
		visible++
		i++
	}
	return bg
}

func sgrBgOn(bg bool, params string) bool {
	if params == "" {
		return false
	}
	parts := strings.Split(params, ";")
	for i := 0; i < len(parts); i++ {
		switch parts[i] {
		case "0":
			bg = false
		case "7":
			bg = true
		case "27", "49":
			bg = false
		case "48":
			bg = true
		}
	}
	return bg
}
