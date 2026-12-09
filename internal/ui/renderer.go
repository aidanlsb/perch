package ui

import (
	"fmt"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/layout"
)

// Renderer paints a browse pane and owns its cursor. Kind is the only
// dispatch key — nothing is inferred from group_by or query_kind.
type Renderer interface {
	Kind() string
	Render(m Model, v *viewState, w, h int, focused bool) string
	Move(v *viewState, delta int)
	MoveH(v *viewState, delta int) bool
	Start(v *viewState)
	End(v *viewState)
	Clamp(v *viewState)
	SelectID(v *viewState, id string) bool
	Selected(v *viewState) *api.Object
	Visible(v *viewState) []api.Object
	Count(v *viewState) string
	Scroll(v *viewState, innerH int) scrollState
	Badge(v *viewState) string
}

func rendererFor(kind string) Renderer {
	switch kind {
	case layout.KindBoard:
		return boardRenderer{}
	case layout.KindDate:
		return dateRenderer{}
	case layout.KindCalendar:
		return calendarRenderer{}
	case layout.KindLinks:
		return linksRenderer{}
	case layout.KindList:
		return listRenderer{}
	default:
		return nil
	}
}

type listRenderer struct{}

func (listRenderer) Kind() string { return layout.KindList }

func (listRenderer) Render(m Model, v *viewState, w, h int, focused bool) string {
	return m.viewList(v, w, h, focused)
}

func (listRenderer) Move(v *viewState, delta int) {
	v.listCur = clamp(v.listCur+delta, 0, max(0, len(v.filtered)-1))
}

func (listRenderer) MoveH(*viewState, int) bool { return false }

func (listRenderer) Start(v *viewState) { v.listCur = 0 }

func (listRenderer) End(v *viewState) { v.listCur = max(0, len(v.filtered)-1) }

func (listRenderer) Clamp(v *viewState) {
	v.listCur = clamp(v.listCur, 0, max(0, len(v.filtered)-1))
}

func (listRenderer) SelectID(v *viewState, id string) bool {
	for i, obj := range v.filtered {
		if obj.ID == id {
			v.listCur = i
			return true
		}
	}
	return false
}

func (listRenderer) Selected(v *viewState) *api.Object {
	if v.listCur < 0 || v.listCur >= len(v.filtered) {
		return nil
	}
	o := v.filtered[v.listCur]
	return &o
}

func (listRenderer) Visible(v *viewState) []api.Object { return v.filtered }

func (listRenderer) Count(v *viewState) string {
	n := len(v.filtered)
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%d/%d", v.listCur+1, n)
}

func (listRenderer) Scroll(v *viewState, innerH int) scrollState {
	n := len(v.filtered) + 1
	off := v.listOff
	if v.listCur < off {
		off = v.listCur
	}
	if v.listCur >= off+innerH-1 {
		off = v.listCur - (innerH - 2)
	}
	if off < 0 {
		off = 0
	}
	return scrollState{offset: off, total: n, view: innerH}
}

func (listRenderer) Badge(v *viewState) string { return v.spec.Kind }

type boardRenderer struct{}

func (boardRenderer) Kind() string { return layout.KindBoard }

func (boardRenderer) Render(m Model, v *viewState, w, h int, focused bool) string {
	return m.viewBoard(v, w, h, focused)
}

func (boardRenderer) Move(v *viewState, delta int) {
	if len(v.board) == 0 {
		return
	}
	col := &v.board[v.boardCol]
	v.boardRow = clamp(v.boardRow+delta, 0, max(0, len(col.Items)-1))
}

func (boardRenderer) MoveH(v *viewState, delta int) bool {
	v.moveBoardCol(delta)
	return true
}

func (boardRenderer) Start(v *viewState) { v.boardRow = 0 }

func (boardRenderer) End(v *viewState) {
	if len(v.board) > 0 {
		v.boardRow = max(0, len(v.board[v.boardCol].Items)-1)
	}
}

func (boardRenderer) Clamp(v *viewState) {
	if len(v.board) == 0 {
		v.boardCol = 0
		v.boardRow = 0
		return
	}
	v.boardCol = clamp(v.boardCol, 0, len(v.board)-1)
	v.boardRow = clamp(v.boardRow, 0, max(0, len(v.board[v.boardCol].Items)-1))
}

func (boardRenderer) SelectID(v *viewState, id string) bool {
	for c := range v.board {
		for r, obj := range v.board[c].Items {
			if obj.ID == id {
				v.boardCol = c
				v.boardRow = r
				return true
			}
		}
	}
	return false
}

func (boardRenderer) Selected(v *viewState) *api.Object {
	if v.boardCol < 0 || v.boardCol >= len(v.board) {
		return nil
	}
	items := v.board[v.boardCol].Items
	if v.boardRow < 0 || v.boardRow >= len(items) {
		return nil
	}
	o := items[v.boardRow]
	return &o
}

func (boardRenderer) Visible(v *viewState) []api.Object {
	var out []api.Object
	for _, c := range v.board {
		out = append(out, c.Items...)
	}
	return out
}

func (boardRenderer) Count(v *viewState) string {
	n := 0
	for _, c := range v.board {
		n += len(c.Items)
	}
	return fmt.Sprintf("%d", n)
}

func (boardRenderer) Scroll(*viewState, int) scrollState { return scrollState{} }

func (boardRenderer) Badge(v *viewState) string { return v.spec.Kind }

type dateRenderer struct{}

func (dateRenderer) Kind() string { return layout.KindDate }

func (dateRenderer) Render(m Model, v *viewState, w, h int, focused bool) string {
	return m.viewDate(v, w, h, focused)
}

func (dateRenderer) Move(v *viewState, delta int) { v.moveDate(delta) }

func (dateRenderer) MoveH(*viewState, int) bool { return false }

func (dateRenderer) Start(v *viewState) {
	v.dateSec = 0
	v.dateRow = 0
}

func (dateRenderer) End(v *viewState) {
	if len(v.dateCols) > 0 {
		v.dateSec = len(v.dateCols) - 1
		v.dateRow = max(0, len(v.dateCols[v.dateSec].Items)-1)
	}
}

func (dateRenderer) Clamp(v *viewState) {
	if len(v.dateCols) == 0 {
		v.dateSec = 0
		v.dateRow = 0
		return
	}
	v.dateSec = clamp(v.dateSec, 0, len(v.dateCols)-1)
	v.dateRow = clamp(v.dateRow, 0, max(0, len(v.dateCols[v.dateSec].Items)-1))
}

func (dateRenderer) SelectID(v *viewState, id string) bool {
	for s := range v.dateCols {
		for r, obj := range v.dateCols[s].Items {
			if obj.ID == id {
				v.dateSec = s
				v.dateRow = r
				return true
			}
		}
	}
	return false
}

func (dateRenderer) Selected(v *viewState) *api.Object {
	if v.dateSec < 0 || v.dateSec >= len(v.dateCols) {
		return nil
	}
	items := v.dateCols[v.dateSec].Items
	if v.dateRow < 0 || v.dateRow >= len(items) {
		return nil
	}
	o := items[v.dateRow]
	return &o
}

func (dateRenderer) Visible(v *viewState) []api.Object {
	var out []api.Object
	for _, c := range v.dateCols {
		out = append(out, c.Items...)
	}
	return out
}

func (dateRenderer) Count(v *viewState) string {
	n := 0
	for _, c := range v.dateCols {
		n += len(c.Items)
	}
	if n == 0 {
		return "0"
	}
	cur := 0
	for i := 0; i < v.dateSec && i < len(v.dateCols); i++ {
		cur += len(v.dateCols[i].Items)
	}
	cur += v.dateRow + 1
	return fmt.Sprintf("%d/%d", clamp(cur, 1, n), n)
}

func (dateRenderer) Scroll(v *viewState, innerH int) scrollState {
	total := 0
	cur := 0
	for si, sec := range v.dateCols {
		if si == v.dateSec {
			cur = total + 1 + v.dateRow
		}
		total += 1 + len(sec.Items)
	}
	off := 0
	if cur >= innerH {
		off = cur - innerH + 1
	}
	return scrollState{offset: off, total: total, view: innerH}
}

func (dateRenderer) Badge(v *viewState) string {
	if v.granularity != "" {
		return v.spec.Kind + " / " + v.granularity
	}
	return v.spec.Kind
}

type calendarRenderer struct{}

func (calendarRenderer) Kind() string { return layout.KindCalendar }

func (calendarRenderer) Render(m Model, v *viewState, w, h int, focused bool) string {
	return m.viewCalendar(v, w, h, focused)
}

func (calendarRenderer) Move(v *viewState, delta int) {
	items := calendarDayItems(v)
	if len(items) == 0 {
		v.calShiftDay(delta)
		return
	}
	next := v.dateRow + delta
	if next >= 0 && next < len(items) {
		v.dateRow = next
		return
	}
	if delta > 0 {
		v.calShiftDay(1)
		v.dateRow = 0
		return
	}
	v.calShiftDay(-1)
	v.dateRow = max(0, len(calendarDayItems(v))-1)
}

func (calendarRenderer) MoveH(v *viewState, delta int) bool {
	v.calShiftDay(delta * 7)
	return true
}

func (calendarRenderer) Start(v *viewState) {
	v.ensureCalDate()
	v.calDate = time.Date(v.calDate.Year(), v.calDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	v.dateRow = 0
}

func (calendarRenderer) End(v *viewState) {
	v.ensureCalDate()
	last := time.Date(v.calDate.Year(), v.calDate.Month()+1, 0, 0, 0, 0, 0, time.UTC)
	v.calDate = last
	v.dateRow = max(0, len(calendarDayItems(v))-1)
}

func (calendarRenderer) Clamp(v *viewState) {
	v.ensureCalDate()
	v.dateRow = clamp(v.dateRow, 0, max(0, len(calendarDayItems(v))-1))
}

func (calendarRenderer) SelectID(v *viewState, id string) bool {
	for _, col := range v.dateCols {
		for r, obj := range col.Items {
			if obj.ID == id {
				if t, err := time.Parse("2006-01-02", col.Key); err == nil {
					v.calDate = t
				}
				v.dateRow = r
				return true
			}
		}
	}
	return false
}

func (calendarRenderer) Selected(v *viewState) *api.Object {
	items := calendarDayItems(v)
	if v.dateRow < 0 || v.dateRow >= len(items) {
		return nil
	}
	o := items[v.dateRow]
	return &o
}

func (calendarRenderer) Visible(v *viewState) []api.Object {
	return calendarDayItems(v)
}

func (calendarRenderer) Count(v *viewState) string {
	n := 0
	for _, c := range v.dateCols {
		if c.Key != "" {
			n += len(c.Items)
		}
	}
	return fmt.Sprintf("%d", n)
}

func (calendarRenderer) Scroll(*viewState, int) scrollState { return scrollState{} }

func (calendarRenderer) Badge(v *viewState) string { return v.spec.Kind }

type linksRenderer struct{}

func (linksRenderer) Kind() string { return layout.KindLinks }

func (linksRenderer) Render(m Model, v *viewState, w, h int, focused bool) string {
	return m.viewLinks(v, w, h, focused)
}

func (linksRenderer) Move(v *viewState, delta int) {
	v.listCur = clamp(v.listCur+delta, 0, max(0, len(v.linkRows)-1))
}

func (linksRenderer) MoveH(*viewState, int) bool { return false }

func (linksRenderer) Start(v *viewState) { v.listCur = 0 }

func (linksRenderer) End(v *viewState) { v.listCur = max(0, len(v.linkRows)-1) }

func (linksRenderer) Clamp(v *viewState) {
	v.listCur = clamp(v.listCur, 0, max(0, len(v.linkRows)-1))
}

func (linksRenderer) SelectID(v *viewState, id string) bool {
	for i, row := range v.linkRows {
		if row.obj.ID == id {
			v.listCur = i
			return true
		}
	}
	return false
}

func (linksRenderer) Selected(v *viewState) *api.Object {
	if v.listCur < 0 || v.listCur >= len(v.linkRows) {
		return nil
	}
	o := v.linkRows[v.listCur].obj
	return &o
}

func (linksRenderer) Visible(v *viewState) []api.Object {
	out := make([]api.Object, len(v.linkRows))
	for i, row := range v.linkRows {
		out[i] = row.obj
	}
	return out
}

func (linksRenderer) Count(v *viewState) string {
	n := len(v.linkRows)
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%d/%d", v.listCur+1, n)
}

func (linksRenderer) Scroll(v *viewState, innerH int) scrollState {
	n := len(v.linkRows) + 1
	off := v.listOff
	if v.listCur < off {
		off = v.listCur
	}
	if v.listCur >= off+innerH-1 {
		off = v.listCur - (innerH - 2)
	}
	if off < 0 {
		off = 0
	}
	return scrollState{offset: off, total: n, view: innerH}
}

func (linksRenderer) Badge(v *viewState) string { return v.spec.Kind }
