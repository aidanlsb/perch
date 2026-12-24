package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewList(v *viewState, width, height int, focused bool) string {
	if len(v.filtered) == 0 {
		return styleMuted.Render(m.emptyListHint())
	}
	g := m.g()
	cols, flex := listColumns(v.filtered, v.listFields, v.spec.Hide, m.typeSchemaFor(v))
	stride := m.rowStride()
	off := v.listOff
	if v.listCur < off {
		off = v.listCur
	}
	rows := max(1, (height-1)/stride)
	if v.listCur >= off+rows {
		off = v.listCur - (rows - 1)
	}
	if off < 0 {
		off = 0
	}

	gutterW := listGutterW
	innerW := max(1, width-gutterW)
	cols, flex = trimListColumns(cols, flex, innerW)
	widths := columnWidths(v.filtered, cols, innerW, flex)
	heads := make([]string, len(cols))
	for i, c := range cols {
		h := columnHeading(c)
		if h != "" {
			h = styleColHead.Render(h)
		}
		heads[i] = h
	}
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", gutterW) + formatRow(heads, widths))
	b.WriteByte('\n')
	end := min(len(v.filtered), off+rows)
	for i := off; i < end; i++ {
		obj := m.labeled(v.filtered[i])
		cells := rowCells(obj, cols)
		sel := i == v.listCur
		marked := v.isMarked(obj.ID)
		line := rowGutterG(g, sel, marked) + formatRowFlex(cells, widths, flex, !sel && !marked)
		st := selectStyle(sel, focused)
		if !sel && marked {
			st = styleRowIdle
		}
		if sel || marked {
			b.WriteString(paintRow(line, width, st, g.Ellipsis))
		} else {
			b.WriteString(st.Render(truncateTo(line, width, g.Ellipsis)))
		}
		b.WriteByte('\n')
		if stride > 1 {
			b.WriteByte('\n')
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) emptyListHint() string {
	if strings.TrimSpace(m.searchQ) != "" {
		return "no matches — esc clear search"
	}
	return "no objects — Space n new  Space a actions  : query"
}

func listColumns(objects []api.Object, fields, hide []string, ts api.TypeSchema) ([]string, int) {
	var cols []string
	flex := 0
	switch {
	case len(fields) > 0:
		cols = append([]string{}, fields...)
		flex = flexColumnIndex(cols)
	case traitRows(objects):
		last := len(api.TraitListColumns) - 1
		cols = append([]string{}, api.TraitListColumns[:last]...)
		cols = append(cols, api.ProjectedNames(objects)...)
		cols = append(cols, api.TraitListColumns[last])
		flex = flexColumnIndex(cols)
	default:
		extras := defaultFields(ts)
		if !objectRowsNeedLabel(objects) {
			cols = append([]string{api.ColID}, extras...)
			flex = -1
		} else {
			cols = append(cols, api.ColTitle, api.ColID)
			skip := ts.NameField
			for _, f := range extras {
				if skip != "" && f == skip {
					continue
				}
				cols = append(cols, f)
			}
			flex = 0
		}
		for _, name := range api.ProjectedNames(objects) {
			if !slices.Contains(cols, name) {
				cols = append(cols, name)
			}
		}
	}
	cols = api.ApplyHide(cols, hide)
	if flex >= len(cols) {
		flex = flexColumnIndex(cols)
	}
	return cols, flex
}

func objectRowsNeedLabel(objects []api.Object) bool {
	n := min(len(objects), 24)
	for i := 0; i < n; i++ {
		t := strings.TrimSpace(objects[i].Title)
		if t != "" && t != objects[i].ID {
			return true
		}
	}
	return false
}

const listGutterW = 3

func columnHeading(c string) string {
	return c
}

func trimListColumns(cols []string, flex, innerW int) ([]string, int) {
	if len(cols) <= 1 {
		if flex < 0 || flex >= len(cols) {
			flex = 0
		}
		return cols, flex
	}
	var keepExtra int
	switch {
	case innerW < 36:
		keepExtra = 0
	case innerW < 48:
		keepExtra = 1
	case innerW < 56:
		keepExtra = 2
	default:
		return cols, flex
	}
	if keepExtra >= len(cols)-1 {
		return cols, flex
	}
	fi := flex
	if fi < 0 || fi >= len(cols) {
		fi = 0
	}
	out := make([]string, 0, 1+keepExtra)
	out = append(out, cols[fi])
	extras := make([]string, 0, keepExtra)
	for i := len(cols) - 1; i >= 0 && len(extras) < keepExtra; i-- {
		if i == fi {
			continue
		}
		extras = append(extras, cols[i])
	}
	for l, r := 0, len(extras)-1; l < r; l, r = l+1, r-1 {
		extras[l], extras[r] = extras[r], extras[l]
	}
	out = append(out, extras...)
	return out, 0
}

func traitRows(objects []api.Object) bool {
	return len(objects) > 0 && objects[0].IsTrait()
}

func flexColumnIndex(cols []string) int {
	for i, c := range cols {
		switch api.CanonicalColumn(c) {
		case api.ColTitle:
			return i
		}
	}
	if len(cols) == 0 {
		return -1
	}
	return 0
}

func rowCells(obj api.Object, cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = rowCell(obj, c)
	}
	return out
}

func rowCell(obj api.Object, col string) string {
	if col == "" {
		return ""
	}
	switch api.CanonicalColumn(col) {
	case api.ColTitle:
		if obj.Title != "" {
			return obj.Title
		}
		return obj.ID
	case api.ColID:
		return obj.ID
	case api.ColType:
		return obj.Type
	case api.ColTrait:
		if s := api.ScalarString(obj.Fields["trait_type"]); s != "" {
			return s
		}
		return api.ScalarString(obj.Fields[col])
	case api.ColValue:
		if s := api.ScalarString(obj.Fields["value"]); s != "" {
			return s
		}
		return api.ScalarString(obj.Fields[col])
	case api.ColPath:
		return obj.FilePath
	case api.ColLine:
		if obj.Line > 0 {
			return strconv.Itoa(obj.Line)
		}
		return ""
	case api.ColSource:
		return api.TraitSource(obj)
	default:
		return api.ScalarString(obj.Value(col))
	}
}

func formatRow(cells []string, widths []int) string {
	return formatRowFlex(cells, widths, -1, false)
}

func formatRowFlex(cells []string, widths []int, flex int, dim bool) string {
	parts := make([]string, len(cells))
	for i, c := range cells {
		w := 8
		if i < len(widths) {
			w = widths[i]
		}
		text := truncate(c, w)
		styled := text
		if dim && flex >= 0 && i != flex && text != "" {
			styled = styleDim.Render(text)
		}
		pad := w - lipgloss.Width(text)
		if pad > 0 {
			styled += strings.Repeat(" ", pad)
		}
		parts[i] = styled
	}
	return strings.Join(parts, "  ")
}

func columnWidths(objects []api.Object, cols []string, total, flex int) []int {
	n := len(cols)
	if n == 0 {
		return nil
	}
	w := make([]int, n)
	for i, c := range cols {
		w[i] = min(24, max(len(c), 4))
	}
	limit := min(len(objects), 40)
	for i := 0; i < limit; i++ {
		cells := rowCells(objects[i], cols)
		for j, cell := range cells {
			if j == flex {
				continue
			}
			if l := lipgloss.Width(cell); l > w[j] {
				w[j] = min(columnCap(cols[j]), l)
			}
		}
	}
	gaps := 2 * (n - 1)
	if flex >= 0 && flex < n {
		others := 0
		for i, x := range w {
			if i != flex {
				others += x
			}
		}
		remain := total - gaps - others
		const minFlex = 12
		if total > 0 && remain < minFlex {
			avail := max(0, total-gaps-minFlex)
			if others > 0 && avail < others {
				scale := float64(avail) / float64(others)
				for i := range w {
					if i == flex {
						continue
					}
					w[i] = max(4, int(float64(w[i])*scale))
				}
			}
			others = 0
			for i, x := range w {
				if i != flex {
					others += x
				}
			}
			remain = total - gaps - others
		}
		if total <= 0 {
			w[flex] = minFlex
		} else {
			w[flex] = max(4, remain)
		}
		return w
	}
	sum := 0
	for _, x := range w {
		sum += x
	}
	sum += gaps
	if sum > total && total > 0 {
		scale := float64(total-gaps) / float64(sum-gaps)
		for i := range w {
			w[i] = max(4, int(float64(w[i])*scale))
		}
	}
	return w
}

func columnCap(col string) int {
	switch api.CanonicalColumn(col) {
	case api.ColTrait, api.ColValue, api.ColLine:
		return 14
	case api.ColSource, api.ColPath:
		return 22
	default:
		return 36
	}
}
