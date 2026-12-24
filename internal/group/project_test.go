package group

import (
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
