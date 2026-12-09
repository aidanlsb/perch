package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewDate(v *viewState, width, height int, focused bool) string {
	if len(v.dateCols) == 0 {
		return styleMuted.Render("no dates — set group_by on this view")
	}
	g := m.g()
	var lines []string
	for si, sec := range v.dateCols {
		head := fmt.Sprintf("%s %s %s %d ", strings.Repeat(g.H, 2), sec.Label, g.Dot, len(sec.Items))
		if w := lipgloss.Width(head); w < width {
			head += strings.Repeat(g.H, width-w)
		}
		lines = append(lines, styleDateHead.Width(width).Render(truncateTo(head, width, g.Ellipsis)))
		for ri, obj := range sec.Items {
			sel := si == v.dateSec && ri == v.dateRow
			marked := v.isMarked(obj.ID)
			label := rowGutterG(g, sel, marked) + m.displayTitle(obj)
			st := selectStyle(sel, focused)
			if !sel && marked {
				st = styleRowIdle
			}
			if sel || marked {
				lines = append(lines, paintRow(label, width, st, g.Ellipsis))
			} else {
				lines = append(lines, st.Render(truncateTo(label, width, g.Ellipsis)))
			}
			if m.rowStride() > 1 {
				lines = append(lines, "")
			}
		}
	}
	total := len(lines)
	curLine := 0
	n := 0
	stride := m.rowStride()
	for si, sec := range v.dateCols {
		n++ // header
		if si == v.dateSec {
			curLine = n + v.dateRow*stride
			break
		}
		n += len(sec.Items) * stride
	}
	off := 0
	if curLine >= height {
		off = curLine - height + 1
	}
	end := min(total, off+height)
	if off > end {
		off = 0
	}
	return strings.Join(lines[off:end], "\n")
}
