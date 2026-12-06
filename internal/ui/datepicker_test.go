package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/dateparse"
	"github.com/charmbracelet/x/ansi"
)

func testPicker() datePicker {
	today := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC) // Sunday
	return newDatePicker(today, today, time.Time{}, "Due date", "")
}

func TestDatePickerNavKeys(t *testing.T) {
	p := testPicker()
	p.handle("h", "")
	if p.output() != "2026-12-05" {
		t.Fatalf("h %s", p.output())
	}
	p.handle("l", "")
	if p.output() != "2026-12-06" {
		t.Fatalf("l %s", p.output())
	}
	p.handle("k", "")
	if p.output() != "2026-11-29" {
		t.Fatalf("k week %s", p.output())
	}
	p.handle("j", "")
	if p.output() != "2026-12-06" {
		t.Fatalf("j week %s", p.output())
	}
	p.handle("H", "")
	if p.output() != "2026-11-06" {
		t.Fatalf("H month %s", p.output())
	}
	p.handle("L", "")
	if p.output() != "2026-12-06" {
		t.Fatalf("L month %s", p.output())
	}
	p.handle("[", "")
	if p.output() != "2026-11-06" {
		t.Fatalf("[ month %s", p.output())
	}
	p.handle("]", "")
	if p.output() != "2026-12-06" {
		t.Fatalf("] month %s", p.output())
	}
	p.handle("h", "")
	p.handle("t", "")
	if p.output() != "2026-12-06" {
		t.Fatalf("t %s", p.output())
	}
}

func TestDatePickerMonthEdge(t *testing.T) {
	today := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	p := newDatePicker(today, today, time.Time{}, "date", "")
	p.handle("L", "")
	if p.output() != "2026-02-28" {
		t.Fatalf("Jan 31 + month = %s", p.output())
	}
}

func TestDatePickerTypedRelative(t *testing.T) {
	p := testPicker()
	p.handle("", "+")
	p.handle("", "3")
	p.handle("", "d")
	if p.err != "" {
		t.Fatalf("err %s", p.err)
	}
	if p.output() != "2026-12-09" {
		t.Fatalf("typed +3d = %s", p.output())
	}
	ok, cancel := p.handle("enter", "")
	if !ok || cancel {
		t.Fatalf("confirm ok=%v cancel=%v err=%s", ok, cancel, p.err)
	}
}

func TestDatePickerTypedISOAndError(t *testing.T) {
	p := testPicker()
	for _, r := range "2026-13-01" {
		p.handle("", string(r))
	}
	if p.err == "" {
		t.Fatal("expected invalid date error")
	}
	ok, _ := p.handle("enter", "")
	if ok {
		t.Fatal("enter should not confirm invalid typed date")
	}
	p.handle("esc", "")
	if p.typed != "" || p.err != "" {
		t.Fatalf("esc should clear typed, got %q %q", p.typed, p.err)
	}
	ok, cancel := p.handle("esc", "")
	if ok || !cancel {
		t.Fatalf("second esc cancels, ok=%v cancel=%v", ok, cancel)
	}
}

func TestDatePickerTypedTodayWord(t *testing.T) {
	p := testPicker()
	p.handle("h", "")
	p.handle("tab", "")
	for _, r := range "tomorrow" {
		p.handle("", string(r))
	}
	if p.output() != "2026-12-07" {
		t.Fatalf("tomorrow = %s typed=%q err=%s", p.output(), p.typed, p.err)
	}
}

func TestDatePickerViewMarksTodayAndFits(t *testing.T) {
	p := testPicker()
	p.mark = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	out := ansi.Strip(p.view(unicodeGlyphs, 36))
	if !strings.Contains(out, "December 2026") {
		t.Fatalf("missing month:\n%s", out)
	}
	if !strings.Contains(out, "Su Mo Tu We Th Fr Sa") {
		t.Fatalf("missing header:\n%s", out)
	}
	if !strings.Contains(out, "2026-12-06") {
		t.Fatalf("missing iso:\n%s", out)
	}
	ascii := ansi.Strip(p.view(asciiGlyphs, 36))
	if strings.Contains(ascii, "▸") || strings.Contains(ascii, "█") {
		t.Fatalf("ascii leaked unicode:\n%s", ascii)
	}
	_ = dateparse.ISO
}
