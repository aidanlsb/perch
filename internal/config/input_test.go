package config

import (
	"strings"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/api"
)

func TestLoadActionInputs(t *testing.T) {
	path := writeTOML(t, `
[views.todos]
query = "open-todos"
kind = "list"

[[views.todos.actions]]
key = "D"
label = "due"
invoke = "trait_add"
args = { trait = "due", value = "{{input.date}}" }
inputs = [ { name = "date", schema = "trait:due", prompt = "Due date" } ]

[[views.todos.actions]]
key = "n"
label = "note"
invoke = "update"
args = { value = "{{input.note}}" }
inputs = [ { name = "note", kind = "text", prompt = "Note", default = "{{value}}" } ]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	acts := f.Views["todos"].Actions
	if len(acts) != 2 {
		t.Fatalf("actions %d", len(acts))
	}
	if acts[0].Invoke != "trait_add" || len(acts[0].Inputs) != 1 {
		t.Fatalf("%+v", acts[0])
	}
	in := acts[0].Inputs[0]
	if in.Name != "date" || in.Schema != "trait:due" || in.Kind != "" || in.Prompt != "Due date" {
		t.Fatalf("%+v", in)
	}
	if acts[1].Inputs[0].Kind != InputKindText || acts[1].Inputs[0].Default != "{{value}}" {
		t.Fatalf("%+v", acts[1].Inputs[0])
	}
}

func TestLoadRejectsInputErrors(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"no kind or schema", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
inputs = [ { name = "date" } ]
`, "exactly one of kind or schema"},
		{"both kind and schema", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
inputs = [ { name = "date", kind = "date", schema = "trait:due" } ]
`, "exactly one of kind or schema"},
		{"unknown kind", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
inputs = [ { name = "date", kind = "calendar" } ]
`, "unknown kind"},
		{"choice without options", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
inputs = [ { name = "pri", kind = "choice" } ]
`, "choice requires options"},
		{"unknown input template", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
args = { value = "{{input.missing}}" }
inputs = [ { name = "date", kind = "date" } ]
`, "unknown template variable"},
		{"bad schema ref", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
inputs = [ { name = "date", schema = "due" } ]
`, "trait:<name> or field:<type>.<field>"},
		{"ref without query", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "set"
inputs = [ { name = "owner", kind = "ref" } ]
`, "ref requires query"},
		{"duplicate input names", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "x"
invoke = "update"
inputs = [ { name = "date", kind = "date" }, { name = "date", kind = "text" } ]
`, "duplicate name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTOML(t, tc.body)
			_, err := Load(path)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q in %v", tc.want, err)
			}
		})
	}
}

func TestParseSchemaRef(t *testing.T) {
	r, err := ParseSchemaRef("trait:due")
	if err != nil || r.Kind != SchemaTrait || r.Name != "due" {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = ParseSchemaRef("field:project.status")
	if err != nil || r.Type != "project" || r.Name != "status" {
		t.Fatalf("%+v %v", r, err)
	}
	for _, s := range []string{"", "due", "field:status", "field:a.b.c", "note:x", "trait:"} {
		if _, err := ParseSchemaRef(s); err == nil {
			t.Fatalf("%q: expected error", s)
		}
	}
}

func TestValidateActionSchemaBindings(t *testing.T) {
	path := writeTOML(t, `
[views.todos]
query = "open-todos"
kind = "list"
[[views.todos.actions]]
key = "D"
label = "due"
invoke = "trait_add"
args = { trait = "due", value = "{{input.date}}" }
inputs = [ { name = "date", schema = "trait:due" } ]
[[views.todos.actions]]
key = "u"
label = "status"
invoke = "set"
args = { status = "{{input.status}}" }
inputs = [ { name = "status", schema = "field:project.status" } ]
[[views.todos.actions]]
key = "x"
label = "ghost"
invoke = "trait_add"
args = { trait = "ghost", value = "{{input.g}}" }
inputs = [ { name = "g", schema = "trait:ghost" } ]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	sch := api.Schema{
		Types: map[string]api.TypeSchema{
			"project": {Name: "project", Fields: map[string]api.FieldSchema{
				"status": {Type: "enum", Values: []string{"open", "done"}},
			}},
		},
		Traits: map[string]api.TraitSchema{
			"due": {Name: "due", Type: "date"},
		},
	}
	warns := f.Validate(sch)
	var ghost string
	for _, w := range warns {
		if strings.Contains(w, "unknown trait") {
			ghost = w
		}
		if strings.Contains(w, `unknown trait "due"`) || strings.Contains(w, `unknown field "status"`) {
			t.Fatalf("false unknown: %s", w)
		}
	}
	if ghost == "" {
		t.Fatalf("expected unknown trait ghost, got %v", warns)
	}
}

func TestWidgetForType(t *testing.T) {
	cases := map[string]string{
		"":         WidgetNone,
		"date":     WidgetDate,
		"datetime": WidgetDate,
		"enum":     WidgetChoice,
		"bool":     WidgetBool,
		"boolean":  WidgetBool,
		"ref":      WidgetRef,
		"ref[]":    WidgetRef,
		"number":   WidgetNumber,
		"string":   WidgetText,
		"url":      WidgetText,
		"string[]": WidgetText,
		"enum[]":   WidgetText,
	}
	for spec, want := range cases {
		if got := WidgetForType(spec); got != want {
			t.Errorf("%q: got %q want %q", spec, got, want)
		}
	}
}

func TestValidateEntered(t *testing.T) {
	now := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	sch := api.Schema{
		Traits: map[string]api.TraitSchema{
			"due":  {Name: "due", Type: "date", Default: "today"},
			"pri":  {Name: "pri", Type: "enum", Values: []string{"low", "high"}},
			"ok":   {Name: "ok", Type: "bool"},
			"n":    {Name: "n", Type: "number"},
			"flag": {Name: "flag"},
			"link": {Name: "link", Type: "url"},
		},
		Types: map[string]api.TypeSchema{
			"project": {Name: "project", Fields: map[string]api.FieldSchema{
				"status": {Type: "enum", Values: []string{"open", "done"}, Required: true},
				"when":   {Type: "date"},
			}},
		},
	}
	t.Run("date relative", func(t *testing.T) {
		got, err := ValidateEntered(ActionInput{Name: "date", Schema: "trait:due"}, "tomorrow", sch, now)
		if err != nil || got != "2026-12-07" {
			t.Fatalf("%q %v", got, err)
		}
	})
	t.Run("enum", func(t *testing.T) {
		got, err := ValidateEntered(ActionInput{Name: "p", Schema: "trait:pri"}, "high", sch, now)
		if err != nil || got != "high" {
			t.Fatalf("%q %v", got, err)
		}
		if _, err := ValidateEntered(ActionInput{Name: "p", Schema: "trait:pri"}, "nope", sch, now); err == nil {
			t.Fatal("expected enum error")
		}
	})
	t.Run("choice options", func(t *testing.T) {
		in := ActionInput{Name: "c", Kind: InputKindChoice, Options: []string{"a", "b"}}
		got, err := ValidateEntered(in, "a", sch, now)
		if err != nil || got != "a" {
			t.Fatalf("%q %v", got, err)
		}
	})
	t.Run("number", func(t *testing.T) {
		got, err := ValidateEntered(ActionInput{Name: "n", Schema: "trait:n"}, "12", sch, now)
		if err != nil || got != "12" {
			t.Fatalf("%q %v", got, err)
		}
		if _, err := ValidateEntered(ActionInput{Name: "n", Schema: "trait:n"}, "x", sch, now); err == nil {
			t.Fatal("expected number error")
		}
	})
	t.Run("required empty", func(t *testing.T) {
		if _, err := ValidateEntered(ActionInput{Name: "date", Kind: InputKindDate}, "", sch, now); err == nil {
			t.Fatal("expected required")
		}
		f := false
		got, err := ValidateEntered(ActionInput{Name: "date", Kind: InputKindDate, Required: &f}, "", sch, now)
		if err != nil || got != "" {
			t.Fatalf("%q %v", got, err)
		}
	})
	t.Run("valueless skip", func(t *testing.T) {
		res, err := ResolveInput(ActionInput{Name: "flag", Schema: "trait:flag"}, sch)
		if err != nil || !res.Skip {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("field required from schema", func(t *testing.T) {
		res, err := ResolveInput(ActionInput{Name: "status", Schema: "field:project.status"}, sch)
		if err != nil || res.Widget != WidgetChoice || !res.Required {
			t.Fatalf("%+v %v", res, err)
		}
		opt := false
		res, err = ResolveInput(ActionInput{Name: "status", Schema: "field:project.status", Required: &opt}, sch)
		if err != nil || res.Required {
			t.Fatalf("explicit required=false: %+v %v", res, err)
		}
	})
	t.Run("url fallback", func(t *testing.T) {
		got, err := ValidateEntered(ActionInput{Name: "u", Schema: "trait:link"}, "https://ex.test", sch, now)
		if err != nil || got != "https://ex.test" {
			t.Fatalf("%q %v", got, err)
		}
		if _, err := ValidateEntered(ActionInput{Name: "u", Schema: "trait:link"}, "not-a-url", sch, now); err == nil {
			t.Fatal("expected url error")
		}
	})
}

func TestResolveDefaultSchemaThenOverride(t *testing.T) {
	sch := api.Schema{
		Traits: map[string]api.TraitSchema{"due": {Name: "due", Type: "date", Default: "today"}},
	}
	row := Row{Value: "2026-01-01"}
	got, err := ActionInput{Name: "date", Schema: "trait:due"}.ResolveDefault(row, sch)
	if err != nil || got != "today" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = ActionInput{Name: "date", Schema: "trait:due", Default: "{{value}}"}.ResolveDefault(row, sch)
	if err != nil || got != "2026-01-01" {
		t.Fatalf("override %q %v", got, err)
	}
}

func TestPrepareInvokeArgsWithInputs(t *testing.T) {
	row := Row{ID: "notes/a.md:trait:0", Inputs: map[string]string{"date": "2026-12-10"}}
	got, err := PrepareInvokeArgs("trait_add", map[string]string{"trait": "due", "value": "{{input.date}}"}, row)
	if err != nil {
		t.Fatal(err)
	}
	if got["reference"] != "notes/a.md:trait:0" || got["trait"] != "due" || got["value"] != "2026-12-10" {
		t.Fatalf("%v", got)
	}
}

func TestEncodeViewWritesInputs(t *testing.T) {
	got, err := EncodeView("todos", View{
		Query:   "open-todos",
		Present: Present{Kind: KindList},
		Actions: []Action{{
			Key: "D", Label: "due", Invoke: "trait_add",
			Args:   map[string]any{"trait": "due", "value": "{{input.date}}"},
			Inputs: []ActionInput{{Name: "date", Schema: "trait:due", Prompt: "Due date"}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`invoke = "trait_add"`,
		`{{input.date}}`,
		`schema = "trait:due"`,
		`name = "date"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}
