package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewBoard(v *viewState, width, height int, focused bool) string {
	if len(v.board) == 0 {
		return styleMuted.Render("no columns — set group_by on this view")
	}
	g := m.g()
	n := len(v.board)
	gutter := 1
	maxCols := max(1, (width+gutter)/(12+gutter))
	start := 0
	if v.boardCol >= maxCols {
		start = v.boardCol - maxCols + 1
	}
	end := min(n, start+maxCols)
	shown := end - start
	gutterW := gutter * max(0, shown-1)
	colW := max(10, (width-gutterW)/max(1, shown))
	metaFields := m.paneMetaFields(v)
	showMeta := colW >= 16 && len(metaFields) > 0

	var cols []string
	for i := start; i < end; i++ {
		c := v.board[i]
		active := i == v.boardCol
		headTxt := truncateTo(fmt.Sprintf("%s  %d", c.Label, len(c.Items)), colW, g.Ellipsis)
		var head string
		if active {
			head = styleBoardHead.Width(colW).Render(headTxt)
		} else {
			head = styleBoardHeadIdle.Width(colW).Render(headTxt)
		}
		var rows []string
		rows = append(rows, head)
		rows = append(rows, styleDim.Width(colW).Render(strings.Repeat(g.H, colW)))
		stride := m.rowStride()
		visible := max(1, (height-2)/stride)
		off := 0
		if active && v.boardRow >= visible {
			off = v.boardRow - visible + 1
		}
		cardW := max(1, colW-1)
		for j := off; j < len(c.Items) && j-off < visible; j++ {
			sel := active && j == v.boardRow
			marked := v.isMarked(c.Items[j].ID)
			title := truncateTo(m.displayTitle(c.Items[j]), cardW, g.Ellipsis)
			line := cardGutterG(g, sel, marked) + title
			st := selectStyle(sel, focused)
			if !sel && marked {
				st = styleRowIdle
			}
			if sel || marked {
				rows = append(rows, paintRow(line, colW, st, g.Ellipsis))
			} else {
				rows = append(rows, st.Width(colW).Render(truncateTo(line, colW, g.Ellipsis)))
			}
			if stride > 1 {
				rows = append(rows, "")
			}
			if showMeta && j-off+1 < visible {
				if meta := cardMeta(c.Items[j], metaFields, v.groupBy, m.displayTitle(c.Items[j])); meta != "" {
					rows = append(rows, styleDim.Width(colW).Render(truncateTo(" "+meta, colW, g.Ellipsis)))
				}
			}
		}
		if len(c.Items) == 0 {
			rows = append(rows, styleDim.Render("empty"))
		}
		cols = append(cols, lipgloss.JoinVertical(lipgloss.Left, rows...))
		if i < end-1 {
			div := styleDim.Render(g.V)
			cols = append(cols, lipgloss.NewStyle().Height(height).Render(div))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cols...)
}

func cardMeta(obj api.Object, fields []string, skip, title string) string {
	var parts []string
	for _, f := range fields {
		if f == "" || f == skip {
			continue
		}
		switch api.CanonicalColumn(f) {
		case api.ColTitle, api.ColID:
			continue
		}
		s := rowCell(obj, f)
		if s == "" || s == title {
			continue
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " · ")
}

func (m Model) paneMetaFields(v *viewState) []string {
	if v == nil {
		return nil
	}
	rows := v.filtered
	if len(rows) == 0 {
		rows = v.objects
	}
	cols, _ := listColumns(rows, v.listFields, v.spec.Hide, m.typeSchemaFor(v))
	return cols
}
