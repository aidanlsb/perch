package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
)

func (v *viewState) ensureCalDate() {
	if v == nil {
		return
	}
	if !v.calDate.IsZero() {
		return
	}
	for _, col := range v.dateCols {
		if t, err := time.Parse("2006-01-02", col.Key); err == nil {
			v.calDate = t
			return
		}
	}
	v.calDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

func (v *viewState) calShiftDay(delta int) {
	v.ensureCalDate()
	v.calDate = v.calDate.AddDate(0, 0, delta)
	v.dateRow = 0
}

func calendarDayItems(v *viewState) []api.Object {
	if v == nil {
		return nil
	}
	v.ensureCalDate()
	key := v.calDate.Format("2006-01-02")
	for _, col := range v.dateCols {
		if col.Key == key {
			return col.Items
		}
	}
	return nil
}

func (m Model) viewCalendar(v *viewState, width, height int, focused bool) string {
	if v == nil {
		return styleMuted.Render("empty")
	}
	v.ensureCalDate()
	g := m.g()
	cur := v.calDate
	var b strings.Builder
	b.WriteString(styleDim.Render(cur.Format("January 2006")) + "\n")
	b.WriteString(styleMuted.Render("Su Mo Tu We Th Fr Sa") + "\n")
	first := time.Date(cur.Year(), cur.Month(), 1, 0, 0, 0, 0, time.UTC)
	startPad := int(first.Weekday())
	days := time.Date(cur.Year(), cur.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	counts := map[int]int{}
	for _, col := range v.dateCols {
		t, err := time.Parse("2006-01-02", col.Key)
		if err != nil || t.Year() != cur.Year() || t.Month() != cur.Month() {
			continue
		}
		counts[t.Day()] = len(col.Items)
	}
	col := 0
	for i := 0; i < startPad; i++ {
		b.WriteString("   ")
		col++
	}
	for d := 1; d <= days; d++ {
		day := time.Date(cur.Year(), cur.Month(), d, 0, 0, 0, 0, time.UTC)
		label := fmt.Sprintf("%2d", d)
		sel := sameDay(day, cur)
		switch {
		case sel:
			label = styleRowSel.Render(label)
		case counts[d] > 0:
			label = styleHeader.Render(label)
		}
		b.WriteString(label)
		col++
		if col == 7 {
			b.WriteByte('\n')
			col = 0
		} else {
			b.WriteByte(' ')
		}
	}
	if col != 0 {
		b.WriteByte('\n')
	}
	items := calendarDayItems(v)
	b.WriteString(styleDim.Render(fmt.Sprintf("%s  %d objects", cur.Format("Mon 2 Jan"), len(items))) + "\n")
	if len(items) == 0 {
		b.WriteString(styleMuted.Render("no objects on this day"))
	} else {
		for i, obj := range items {
			sel := i == v.dateRow
			label := rowGutterG(g, sel, v.isMarked(obj.ID)) + m.displayTitle(obj)
			st := selectStyle(sel, focused)
			if sel || v.isMarked(obj.ID) {
				b.WriteString(paintRow(label, width, st, g.Ellipsis))
			} else {
				b.WriteString(st.Render(truncateTo(label, width, g.Ellipsis)))
			}
			if i < len(items)-1 {
				b.WriteByte('\n')
			}
		}
	}
	out := strings.TrimRight(b.String(), "\n")
	lines := strings.Split(out, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for i := range lines {
		lines[i] = truncateTo(lines[i], width, g.Ellipsis)
	}
	return strings.Join(lines, "\n")
}
