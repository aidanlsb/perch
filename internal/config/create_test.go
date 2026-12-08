package config

import (
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
)

func TestLoadCreateKeysAndAfterCreate(t *testing.T) {
	path := writeTOML(t, `
after_create = "open"

[create.keys]
t = "todo"
p = "project"

[views.kanban]
type = "item"
kind = "board"
group_by = "state"
after_create = "select"

[[views.kanban.actions]]
key = "n"
label = "new todo"
create = { type = "todo", fields = { project = "{{id}}" } }
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.AfterCreateMode() != AfterCreateOpen {
		t.Fatalf("global %q", f.AfterCreateMode())
	}
	if f.Views["kanban"].AfterCreateMode(f.AfterCreateMode()) != AfterCreateSelect {
		t.Fatalf("view %q", f.Views["kanban"].AfterCreate)
	}
	if got, ok := f.CreateTypeForKey("t"); !ok || got != "todo" {
		t.Fatalf("pin t: %q %v", got, ok)
	}
	if f.PinForType("project") != "p" {
		t.Fatalf("pin for project %q", f.PinForType("project"))
	}
	act := f.Views["kanban"].Actions[0]
	if !act.IsCreate() || act.CreateType() != "todo" {
		t.Fatalf("%+v", act)
	}
	if act.CreateFields()["project"] != "{{id}}" {
		t.Fatalf("fields %+v", act.CreateFields())
	}
}

func TestLoadRejectsReservedCreateKey(t *testing.T) {
	path := writeTOML(t, `
[create.keys]
n = "todo"

[views.t]
type = "item"
kind = "list"
`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("want reserved, got %v", err)
	}
}

func TestLoadAllowsFormerSchemaCreateKeys(t *testing.T) {
	path := writeTOML(t, `
[create.keys]
a = "todo"
s = "project"
T = "item"

[views.t]
type = "item"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := f.CreateTypeForKey("a"); !ok || got != "todo" {
		t.Fatalf("pin a: %q %v", got, ok)
	}
	if got, ok := f.CreateTypeForKey("T"); !ok || got != "item" {
		t.Fatalf("pin T: %q %v", got, ok)
	}
}

func TestLoadRejectsBadAfterCreate(t *testing.T) {
	path := writeTOML(t, `
after_create = "teleport"

[views.t]
type = "item"
kind = "list"
`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "after_create") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadRejectsCreatePlusInvoke(t *testing.T) {
	path := writeTOML(t, `
[views.t]
type = "item"
kind = "list"
[[views.t.actions]]
key = "n"
label = "new"
invoke = "new"
create = { type = "todo" }
`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "exactly one of invoke, open, or create") {
		t.Fatalf("got %v", err)
	}
}

func TestCheckCreateKeysAndAction(t *testing.T) {
	path := writeTOML(t, `
[create.keys]
nn = "todo"

[views.t]
type = "item"
kind = "list"
[[views.t.actions]]
key = "n"
label = "new"
create = { type = "todo", fields = { project = "{{nope}}" } }
`)
	issues := Check(path)
	var msgs []string
	for _, is := range issues {
		msgs = append(msgs, is.Message)
	}
	joined := strings.Join(msgs, "\n")
	if !strings.Contains(joined, "single character") {
		t.Fatalf("want key length error in %v", msgs)
	}
	if !strings.Contains(joined, "unknown template variable") {
		t.Fatalf("want template error in %v", msgs)
	}
}

func TestValidateWarnsUnknownCreateTypes(t *testing.T) {
	path := writeTOML(t, `
[create.keys]
t = "ghost"

[views.kanban]
type = "item"
kind = "list"
[[views.kanban.actions]]
key = "n"
label = "new"
create = { type = "also-ghost" }
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	schema := api.Schema{Types: map[string]api.TypeSchema{"item": {Name: "item"}}}
	warns := f.Validate(schema)
	joined := strings.Join(warns, "\n")
	if !strings.Contains(joined, `unknown type "ghost"`) {
		t.Fatalf("pin: %v", warns)
	}
	if !strings.Contains(joined, `unknown create type "also-ghost"`) {
		t.Fatalf("action: %v", warns)
	}
}

func TestEncodeViewWritesCreateAction(t *testing.T) {
	got, err := EncodeView("kanban", View{
		Type:    "item",
		Present: Present{Kind: KindBoard, GroupBy: "state"},
		Actions: []Action{
			{Key: "n", Label: "new todo", Create: &ActionCreate{Type: "todo", Fields: map[string]string{"project": "{{id}}"}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`key = "n"`,
		`create = { type = "todo", fields = { project = "{{id}}" } }`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestDefaultAfterCreateIsSelect(t *testing.T) {
	f, err := Parse("config.toml", `
[views.t]
type = "item"
kind = "list"
`)
	if err != nil {
		t.Fatal(err)
	}
	if f.AfterCreateMode() != AfterCreateSelect {
		t.Fatalf("%q", f.AfterCreateMode())
	}
	if f.Views["t"].AfterCreateMode(f.AfterCreateMode()) != AfterCreateSelect {
		t.Fatalf("view %q", f.Views["t"].AfterCreateMode(""))
	}
}
