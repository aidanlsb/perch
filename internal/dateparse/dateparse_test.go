package dateparse

import (
	"testing"
	"time"
)

func TestParseISOAndRelative(t *testing.T) {
	now := time.Date(2026, 12, 6, 15, 4, 0, 0, time.UTC) // Sunday
	cases := []struct {
		in   string
		want string
	}{
		{"2026-12-10", "2026-12-10"},
		{" today ", "2026-12-06"},
		{"tomorrow", "2026-12-07"},
		{"+3d", "2026-12-09"},
		{"+2w", "2026-12-20"},
		{"+1m", "2027-01-06"},
		{"-1d", "2026-12-05"},
		{"sunday", "2026-12-06"},
		{"monday", "2026-12-07"},
		{"Saturday", "2026-12-12"},
		{"fri", "2026-12-11"},
	}
	for _, tc := range cases {
		got, err := Parse(tc.in, now)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if Format(got, "") != tc.want {
			t.Fatalf("%q: got %s want %s", tc.in, Format(got, ""), tc.want)
		}
	}
}

func TestParseMonthAndWeekEdges(t *testing.T) {
	jan31 := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	got, err := Parse("+1m", jan31)
	if err != nil {
		t.Fatal(err)
	}
	if Format(got, "") != "2026-02-28" {
		t.Fatalf("jan 31 +1m = %s, want 2026-02-28", Format(got, ""))
	}
	leap := time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)
	got, err = Parse("+1m", leap)
	if err != nil {
		t.Fatal(err)
	}
	if Format(got, "") != "2024-02-29" {
		t.Fatalf("leap +1m = %s", Format(got, ""))
	}
	sun := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	got, err = Parse("+1w", sun)
	if err != nil {
		t.Fatal(err)
	}
	if got.Weekday() != time.Sunday || Format(got, "") != "2026-12-13" {
		t.Fatalf("+1w from sunday = %s %s", Format(got, ""), got.Weekday())
	}
}

func TestParseRejects(t *testing.T) {
	now := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	for _, in := range []string{"", "nope", "2026-13-01", "2026-12-32", "++1d", "3d", "next friday"} {
		if _, err := Parse(in, now); err == nil {
			t.Fatalf("%q: expected error", in)
		}
	}
}

func TestAddMonthsClamp(t *testing.T) {
	got := AddMonths(time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC), 1)
	if Format(got, "") != "2026-04-30" {
		t.Fatalf("got %s", Format(got, ""))
	}
	got = AddMonths(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), 1)
	if Format(got, "") != "2027-01-15" {
		t.Fatalf("got %s", Format(got, ""))
	}
}

func TestFormatCustom(t *testing.T) {
	d := time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC)
	if got := Format(d, "02 Jan 2006"); got != "04 Jul 2026" {
		t.Fatalf("%q", got)
	}
}
