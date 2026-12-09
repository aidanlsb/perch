package ui

import (
	"strings"

	"github.com/aidanlsb/perch/internal/api"
)

type linkRow struct {
	obj   api.Object
	depth int
}

func buildLinkTree(objects []api.Object) []linkRow {
	children := map[string][]api.Object{}
	var roots []api.Object
	inSet := map[string]bool{}
	for _, o := range objects {
		inSet[o.ID] = true
	}
	used := map[string]bool{}
	for _, o := range objects {
		parent := strings.TrimSpace(o.ObjectID)
		if parent != "" && parent != o.ID {
			children[parent] = append(children[parent], o)
			used[o.ID] = true
		}
	}
	for _, o := range objects {
		if used[o.ID] {
			continue
		}
		roots = append(roots, o)
	}
	for parent, kids := range children {
		if inSet[parent] {
			continue
		}
		roots = append(roots, api.Object{ID: parent, Title: parent, Kind: "object"})
		_ = kids
	}
	var out []linkRow
	var walk func(api.Object, int)
	seen := map[string]bool{}
	walk = func(o api.Object, depth int) {
		if seen[o.ID] {
			return
		}
		seen[o.ID] = true
		out = append(out, linkRow{obj: o, depth: depth})
		for _, c := range children[o.ID] {
			walk(c, depth+1)
		}
	}
	for _, r := range roots {
		walk(r, 0)
	}
	return out
}

func (m Model) viewLinks(v *viewState, width, height int, focused bool) string {
	if v == nil || len(v.linkRows) == 0 {
		return styleMuted.Render("no links")
	}
	g := m.g()
	off := v.listOff
	if v.listCur < off {
		off = v.listCur
	}
	if v.listCur >= off+height {
		off = v.listCur - height + 1
	}
	if off < 0 {
		off = 0
	}
	v.listOff = off
	end := off + height
	if end > len(v.linkRows) {
		end = len(v.linkRows)
	}
	var b strings.Builder
	for i := off; i < end; i++ {
		row := v.linkRows[i]
		sel := i == v.listCur
		indent := strings.Repeat("  ", row.depth)
		branch := "• "
		if row.depth > 0 {
			branch = "└ "
		}
		label := rowGutterG(g, sel, v.isMarked(row.obj.ID)) + indent + branch + m.displayTitle(row.obj)
		st := selectStyle(sel, focused)
		if sel || v.isMarked(row.obj.ID) {
			b.WriteString(paintRow(label, width, st, g.Ellipsis))
		} else {
			b.WriteString(st.Render(truncateTo(label, width, g.Ellipsis)))
		}
		if i < end-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
