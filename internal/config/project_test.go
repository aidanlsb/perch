package config

import (
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
)

const projectView = `[views.todos]
query = "todos"
kind = "list"
fields = ["content", "due"]
sort = "due"

[views.todos.project]
due = { query = "trait:due at($t)", select = "value" }
`

func TestProjectRoundTrips(t *testing.T) {
	f, err := Parse("c.toml", projectView)
	if err != nil {
		t.Fatal(err)
	}
	v := f.Views["todos"]
	want := api.Projection{Query: "trait:due at($t)", Select: "value"}
	if v.Project["due"] != want {
		t.Fatalf("project = %#v", v.Project)
	}
	if got := (Present{}).FromSpec(v.Spec("todos")).Project["due"]; got != want {
		t.Fatalf("spec round trip = %#v", got)
	}
	v.Project["quoted"] = api.Projection{Query: `trait:tag .value=="a b" at($t)`, Select: "value"}
	block, err := EncodeView("todos", v)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse("c.toml", block)
	if err != nil {
		t.Fatalf("%v\n%s", err, block)
	}
	if got := again.Views["todos"].Project; len(got) != 2 || got["quoted"] != v.Project["quoted"] {
		t.Fatalf("encoded project = %#v\n%s", got, block)
	}
	// Rewriting the view must replace the old sub-table, not duplicate it.
	next := replaceOrAppend(projectView, "views", "todos", block)
	if _, err := Parse("c.toml", next); err != nil {
		t.Fatalf("%v\n%s", err, next)
	}
}

func TestProjectRejectsBadEntries(t *testing.T) {
	for name, tc := range map[string]struct{ entry, want string }{
		"reserved":       {`value = { query = "trait:due at($t)", select = "value" }`, "reserved column"},
		"bad name":       {`"due date" = { query = "trait:due at($t)", select = "value" }`, "invalid project name"},
		"missing select": {`due = { query = "trait:due at($t)" }`, "needs query and select"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse("c.toml", "[views.todos]\nquery = \"todos\"\nkind = \"list\"\n[views.todos.project]\n"+tc.entry+"\n")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestProjectPanelOverridesView(t *testing.T) {
	f, err := Parse("c.toml", projectView+`
[layouts.work]
panels = [
  { view = "todos", project = { due = { query = "trait:start at($t)", select = "value" } } },
]
`)
	if err != nil {
		t.Fatal(err)
	}
	v := f.Layouts["work"].Panels[0].AsView(f.Views)
	if got := v.Project["due"].Query; got != "trait:start at($t)" {
		t.Fatalf("panel project query = %q", got)
	}
}

func TestValidateProject(t *testing.T) {
	f, err := Parse("c.toml", projectView)
	if err != nil {
		t.Fatal(err)
	}
	schema := func(rql string) api.Schema {
		return api.Schema{Queries: map[string]api.SavedQuery{"todos": {Name: "todos", Query: rql}}}
	}
	if warns := f.Validate(schema("trait:todo as $t .value==true")); len(warns) != 0 {
		t.Fatalf("unexpected warnings: %v", warns)
	}
	warns := f.Validate(schema("trait:todo .value==true"))
	if len(warns) != 1 || !strings.Contains(warns[0], "needs a binding") {
		t.Fatalf("warnings = %v", warns)
	}
}
