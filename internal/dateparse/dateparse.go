// Package dateparse resolves ISO dates and a small set of relative forms.
package dateparse

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const ISO = "2006-01-02"

// Parse resolves s to a date. now is today (time-of-day ignored).
//
// Accepted:
//   - ISO YYYY-MM-DD
//   - today, tomorrow
//   - +Nd, +Nw, +Nm (and the same with a leading minus)
//   - weekday names (today if it matches, otherwise the next occurrence)
func Parse(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}
	now = truncateDay(now)
	if t, err := time.Parse(ISO, s); err == nil {
		return truncateDay(t), nil
	}
	switch s {
	case "today":
		return now, nil
	case "tomorrow":
		return now.AddDate(0, 0, 1), nil
	}
	if t, ok := parseOffset(s, now); ok {
		return t, nil
	}
	if t, ok := parseWeekday(s, now); ok {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("invalid date %q", s)
}

// Format renders t with layout. Empty layout is ISO YYYY-MM-DD.
func Format(t time.Time, layout string) string {
	layout = strings.TrimSpace(layout)
	if layout == "" {
		layout = ISO
	}
	return t.Format(layout)
}

// AddMonths shifts t by n months, clamping the day to the last day of the
// target month (Jan 31 + 1 month → Feb 28/29, not March).
func AddMonths(t time.Time, n int) time.Time {
	year, month, day := t.Date()
	first := time.Date(year, month+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := daysInMonth(first)
	if day > last {
		day = last
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, time.UTC)
}

func daysInMonth(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func truncateDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func parseOffset(s string, now time.Time) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	sign := 1
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		sign = -1
		s = s[1:]
	default:
		return time.Time{}, false
	}
	if s == "" {
		return time.Time{}, false
	}
	unit := s[len(s)-1]
	num := s[:len(s)-1]
	if num == "" {
		return time.Time{}, false
	}
	for _, r := range num {
		if r < '0' || r > '9' {
			return time.Time{}, false
		}
	}
	n, err := strconv.Atoi(num)
	if err != nil {
		return time.Time{}, false
	}
	n *= sign
	switch unit {
	case 'd':
		return now.AddDate(0, 0, n), true
	case 'w':
		return now.AddDate(0, 0, n*7), true
	case 'm':
		return AddMonths(now, n), true
	}
	return time.Time{}, false
}

func parseWeekday(s string, now time.Time) (time.Time, bool) {
	want, ok := weekdayName(s)
	if !ok {
		return time.Time{}, false
	}
	cur := now.Weekday()
	delta := (int(want) - int(cur) + 7) % 7
	return now.AddDate(0, 0, delta), true
}

func weekdayName(s string) (time.Weekday, bool) {
	s = strings.TrimRightFunc(s, func(r rune) bool {
		return unicode.IsPunct(r)
	})
	switch s {
	case "sun", "sunday":
		return time.Sunday, true
	case "mon", "monday":
		return time.Monday, true
	case "tue", "tues", "tuesday":
		return time.Tuesday, true
	case "wed", "wednesday":
		return time.Wednesday, true
	case "thu", "thur", "thurs", "thursday":
		return time.Thursday, true
	case "fri", "friday":
		return time.Friday, true
	case "sat", "saturday":
		return time.Saturday, true
	}
	return 0, false
}
