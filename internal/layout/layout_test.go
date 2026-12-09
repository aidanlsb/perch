package layout

import (
	"testing"

	"github.com/aidanlsb/perch/internal/api"
)

func itemSchema() api.TypeSchema {
	return api.TypeSchema{
		Name:       "item",
		NameField:  "label",
		FieldOrder: []string{"label", "xyz", "when", "owner"},
		Fields: map[string]api.FieldSchema{
			"label": {Type: "string"},
			"xyz":   {Type: "enum", Values: []string{"a", "b", "c"}},
			"when":  {Type: "date"},
			"owner": {Type: "ref", Target: "person"},
		},
	}
}

func TestDefaultListOnly(t *testing.T) {
	ls := DefaultList(itemSchema())
	if ls.Kind != KindList || ls.Name != "List" || ls.Sort != "label" {
		t.Fatalf("%+v", ls)
	}
	empty := DefaultList(api.TypeSchema{
		Fields: map[string]api.FieldSchema{
			"xyz":  {Type: "enum", Values: []string{"a"}},
			"when": {Type: "date"},
		},
	})
	if empty.Kind != KindList || empty.GroupBy != "" {
		t.Fatalf("browse must not invent board/date, got %+v", empty)
	}
}

func TestNextGranularity(t *testing.T) {
	s := Spec{Kind: KindDate, GroupBy: "when", Granularity: GranDay}
	s = NextGranularity(s)
	if s.Granularity != GranWeek {
		t.Fatal(s.Granularity)
	}
	s = NextGranularity(s)
	if s.Granularity != GranMonth {
		t.Fatal(s.Granularity)
	}
	s = NextGranularity(s)
	if s.Granularity != GranDay {
		t.Fatal(s.Granularity)
	}
	list := NextGranularity(Spec{Kind: KindList})
	if list.Kind != KindList {
		t.Fatal(list)
	}
}

func TestAppendFilter(t *testing.T) {
	if got := AppendFilter("type:item", ".xyz==a"); got != "type:item .xyz==a" {
		t.Fatal(got)
	}
	if got := AppendFilter("type:item", ""); got != "type:item" {
		t.Fatal(got)
	}
}

func TestApplyBoardGroups(t *testing.T) {
	ts := itemSchema()
	objs := []api.Object{
		{ID: "a", Title: "A", Fields: map[string]any{"xyz": "b"}},
		{ID: "b", Title: "B", Fields: map[string]any{"xyz": "idea"}},
	}
	r := Apply(objs, Spec{Kind: KindBoard, GroupBy: "xyz"}, ts, "", false)
	if len(r.Board) < 3 {
		t.Fatalf("cols %d", len(r.Board))
	}
	r = Apply(objs, Spec{Kind: KindList}, ts, "ida", true)
	if len(r.Objects) != 1 || r.Objects[0].Title != "B" {
		t.Fatalf("fuzzy %+v", r.Objects)
	}
}

func TestApplyCalendarGroupsByDay(t *testing.T) {
	ts := itemSchema()
	objs := []api.Object{
		{ID: "a", Title: "A", Fields: map[string]any{"when": "2026-10-01"}},
		{ID: "b", Title: "B", Fields: map[string]any{"when": "2026-10-02"}},
	}
	r := Apply(objs, Spec{Kind: KindCalendar, GroupBy: "when"}, ts, "", false)
	if len(r.Date) != 2 {
		t.Fatalf("days %d", len(r.Date))
	}
}

func TestNormalizeDoesNotInferKind(t *testing.T) {
	s := Spec{GroupBy: "xyz"}.Normalize()
	if s.Kind != "" {
		t.Fatalf("empty kind must stay empty, got %q", s.Kind)
	}
	s = Spec{GroupBy: "when", Granularity: GranWeek}.Normalize()
	if s.Kind != "" {
		t.Fatalf("must not infer date from group_by, got %q", s.Kind)
	}
	s = Spec{Kind: "kanban"}.Normalize()
	if s.Kind != "kanban" {
		t.Fatalf("unknown kind must stay as written, got %q", s.Kind)
	}
}
