package group

import (
	"slices"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
)

func dueRow(id string, due ...any) api.Object {
	return api.Object{ID: id, Title: id, Projected: map[string]any{"due": append([]any{}, due...)}}
}

func TestProjectedSortPutsMissingLast(t *testing.T) {
	rows := []api.Object{dueRow("none"), dueRow("late", "2026-12-30"), dueRow("soon", "2026-12-01")}
	for spec, want := range map[string][3]string{
		"due":      {"soon", "late", "none"},
		"due desc": {"late", "soon", "none"},
	} {
		got := SortObjects(rows, spec)
		for i, id := range want {
			if got[i].ID != id {
				t.Fatalf("%s: row %d = %s, want %s", spec, i, got[i].ID, id)
			}
		}
	}
}

func TestProjectedSortBreaksDueDateTiesByPriority(t *testing.T) {
	row := func(id, due, priority string) api.Object {
		o := dueRow(id, due)
		o.Projected["priority"] = []any{priority}
		return o
	}
	rows := []api.Object{
		row("a-low", "2026-12-02", "low"),
		row("b-medium", "2026-12-02", "medium"),
		row("c-high", "2026-12-02", "high"),
		row("d-unranked", "2026-12-02", "other"),
		row("e-no-priority", "2026-12-02", ""),
		row("f-early", "2026-12-01", "low"),
		row("g-undated-low", "", "low"),
		row("h-undated-high", "", "high"),
	}
	spec, err := CanonicalSort("due ASC, priority order HIGH medium low")
	if err != nil || spec != "due, priority order high medium low" {
		t.Fatalf("%q %v", spec, err)
	}
	got := ids(SortObjects(rows, spec))
	want := []string{"f-early", "c-high", "b-medium", "a-low", "d-unranked", "e-no-priority", "h-undated-high", "g-undated-low"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestProjectedGroupBy(t *testing.T) {
	rows := []api.Object{dueRow("a", "2026-12-01"), dueRow("b")}
	cols := Date(rows, "due", "day")
	if len(cols) != 2 || cols[0].Key != "2026-12-01" || cols[1].Items[0].ID != "b" {
		t.Fatalf("date columns = %#v", cols)
	}
	cols = Board(rows, "due", api.TypeSchema{})
	if len(cols) != 2 || cols[0].Key != "2026-12-01" || cols[1].Items[0].ID != "b" {
		t.Fatalf("board columns = %#v", cols)
	}
}
