package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/aidanlsb/perch/internal/layout"
)

func TestUnknownKindDoesNotRenderAsList(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	p := m.p()
	p.spec.Kind = "kanban"
	p.applyFilterAndGroup(api.TypeSchema{})
	out := m.viewPane(p, 40, 10, true)
	if !strings.Contains(out, "unknown kind kanban") {
		t.Fatalf("got %q", out)
	}
	if strings.Contains(out, "Alpha") {
		t.Fatalf("must not fall through to list: %s", out)
	}
}

func TestCalendarRendersMonthGrid(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	p := m.p()
	p.spec = layout.Spec{Kind: layout.KindCalendar, GroupBy: "due"}.Normalize()
	p.calDate = time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	out := m.viewPane(p, 40, 16, true)
	if !strings.Contains(out, "October 2026") {
		t.Fatalf("month: %s", out)
	}
	if !strings.Contains(out, "Su Mo Tu We Th Fr Sa") {
		t.Fatalf("grid: %s", out)
	}
	if !strings.Contains(out, "Alpha") {
		t.Fatalf("object on day: %s", out)
	}
	if rendererFor(p.spec.Kind) == nil {
		t.Fatal("calendar renderer")
	}
}

func TestLinksRendersTreeFromSource(t *testing.T) {
	m := loadBrowse(t)
	p := m.p()
	p.spec = layout.Spec{Kind: layout.KindLinks}.Normalize()
	p.objects = []api.Object{
		{ID: "projects/a", Title: "Alpha", Type: "project", Kind: "object"},
		{ID: "link-1", Title: "people/freya", Type: "project", Kind: "link", ObjectID: "projects/a"},
		{ID: "link-2", Title: "people/odin", Type: "project", Kind: "link", ObjectID: "projects/a"},
	}
	p.applyFilterAndGroup(api.TypeSchema{})
	if n := len(p.linkRows); n != 3 {
		t.Fatalf("rows %d", n)
	}
	out := m.viewPane(p, 40, 10, true)
	if !strings.Contains(out, "Alpha") || !strings.Contains(out, "people/freya") {
		t.Fatalf("%s", out)
	}
	if !strings.Contains(out, "└") {
		t.Fatalf("missing tree branch: %s", out)
	}
}

func TestCalendarConfigRequiresGroupBy(t *testing.T) {
	_, err := config.Parse("config.toml", `
[views.cal]
type = "project"
kind = "calendar"
`)
	if err == nil || !strings.Contains(err.Error(), "calendar layouts require group_by") {
		t.Fatalf("got %v", err)
	}
	f, err := config.Parse("config.toml", `
[views.cal]
type = "project"
kind = "calendar"
group_by = "due"
`)
	if err != nil {
		t.Fatal(err)
	}
	if f.Views["cal"].Kind != layout.KindCalendar {
		t.Fatalf("%+v", f.Views["cal"])
	}
}

func TestLinksConfigNeedsNoGroupBy(t *testing.T) {
	f, err := config.Parse("config.toml", `
[views.web]
type = "project"
kind = "links"
`)
	if err != nil {
		t.Fatal(err)
	}
	if f.Views["web"].Kind != layout.KindLinks {
		t.Fatalf("%+v", f.Views["web"])
	}
}
