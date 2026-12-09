package config

import (
	"strings"
	"testing"
)

func TestLoadViewActions(t *testing.T) {
	path := writeTOML(t, `
[views.todos]
query = "open-todos"
kind = "list"

[[views.todos.actions]]
key = "d"
label = "done"
invoke = "update"
args = { trait = "todo", value = "done" }
after = "exit"

[[views.todos.actions]]
key = "t"
label = "open project"
open = { view = "projects" }

[views.projects]
type = "item"
kind = "board"
group_by = "state"

[[views.projects.actions]]
key = "o"
label = "open"
invoke = "set"
args = { state = "open" }

[[views.projects.actions]]
key = "T"
label = "todos"
open = { query = "trait:todo refs:{{id}}" }
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	todos := f.Views["todos"].Actions
	if len(todos) != 2 {
		t.Fatalf("todos actions %d", len(todos))
	}
	if todos[0].Key != "d" || todos[0].Invoke != "update" || todos[0].After != AfterExit {
		t.Fatalf("%+v", todos[0])
	}
	if todos[0].ArgStrings()["trait"] != "todo" || todos[0].ArgStrings()["value"] != "done" {
		t.Fatalf("args %+v", todos[0].Args)
	}
	if !todos[1].IsOpen() || todos[1].OpenView() != "projects" {
		t.Fatalf("open view %+v", todos[1])
	}
	proj := f.Views["projects"].Actions
	if len(proj) != 2 || proj[1].OpenQuery() != "trait:todo refs:{{id}}" {
		t.Fatalf("%+v", proj)
	}
}

func TestLoadRejectsActionErrors(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"missing key", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
label = "done"
invoke = "update"
`, "key is required"},
		{"missing label", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
invoke = "update"
`, "label is required"},
		{"neither invoke nor open", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
`, "exactly one of invoke, open, or create"},
		{"both invoke and open", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "update"
open = { query = "type:item" }
`, "exactly one of invoke, open, or create"},
		{"both query and view", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
open = { query = "type:item", view = "other" }
[views.other]
type = "item"
kind = "list"
`, "open must set exactly one of query or view"},
		{"unknown view", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "open"
open = { view = "ghost" }
`, "unknown view"},
		{"reserved key", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "j"
label = "done"
invoke = "update"
`, "reserved"},
		{"duplicate keys", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "update"
[[views.t.actions]]
key = "d"
label = "also"
invoke = "update"
`, "duplicate key"},
		{"bad after", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "update"
after = "explode"
`, "unknown after"},
		{"bad template", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "update"
args = { value = "{{nope}}" }
`, "unknown template variable"},
		{"non-invokable", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "path"
`, "cannot be invoked"},
		{"invalid command id", `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "Not A Command"
`, "not an rvn api command name"},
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

func TestCheckActionUnknownCommandAndOverrideWarning(t *testing.T) {
	path := writeTOML(t, `
[views.t]
query = "q"
kind = "list"

[[views.t.actions]]
key = "x"
label = "done"
invoke = "not_a_real_command"

[[views.t.actions]]
key = "d"
label = "ok"
invoke = "update"
args = { value = "false" }
`)
	issues := Check(path)
	var errs, warns []string
	for _, is := range issues {
		if is.Level == IssueWarning {
			warns = append(warns, is.Message)
			continue
		}
		errs = append(errs, is.Message)
	}
	if len(errs) != 1 || !strings.Contains(errs[0], `unknown command "not_a_real_command"`) {
		t.Fatalf("errors %v", errs)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], `overrides a built-in`) {
		t.Fatalf("warnings %v", warns)
	}
}

func TestCheckReservedKeyIsError(t *testing.T) {
	path := writeTOML(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "esc"
label = "nope"
invoke = "update"
`)
	issues := Check(path)
	if len(issues) == 0 {
		t.Fatal("expected issue")
	}
	if issues[0].Level == IssueWarning {
		t.Fatalf("reserved key should be an error: %+v", issues)
	}
	if !strings.Contains(issues[0].Message, "reserved") {
		t.Fatalf("%+v", issues)
	}
}

func TestCheckRejectsSpaceAReservedActionKeys(t *testing.T) {
	for _, key := range []string{"a", "s"} {
		path := writeTOML(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "`+key+`"
label = "nope"
invoke = "update"
`)
		issues := Check(path)
		if len(issues) == 0 {
			t.Fatalf("key %q: expected issue", key)
		}
		if issues[0].Level == IssueWarning {
			t.Fatalf("key %q: reserved should be an error: %+v", key, issues)
		}
		if !strings.Contains(issues[0].Message, "reserved") {
			t.Fatalf("key %q: %+v", key, issues)
		}
	}
}

func TestLoadUnknownCommandIsOK(t *testing.T) {
	path := writeTOML(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "custom"
invoke = "not_a_real_command"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Views["t"].Actions[0].Invoke != "not_a_real_command" {
		t.Fatalf("%+v", f.Views["t"].Actions)
	}
}

func TestPrepareInvokeArgsInjectsIdentityAndSetFields(t *testing.T) {
	row := Row{ID: "notes/a.md:trait:0", Fields: map[string]any{"status": "idea"}}
	got, err := PrepareInvokeArgs("update", map[string]string{"trait": "todo", "value": "done"}, row)
	if err != nil {
		t.Fatal(err)
	}
	if got["ref"] != "notes/a.md:trait:0" || got["trait"] != "todo" || got["value"] != "done" {
		t.Fatalf("%v", got)
	}

	set, err := PrepareInvokeArgs("set", map[string]string{"state": "open"}, Row{ID: "items/a"})
	if err != nil {
		t.Fatal(err)
	}
	if set["reference"] != "items/a" {
		t.Fatalf("%v", set)
	}
	fields, _ := set["fields-json"].(map[string]any)
	if fields["state"] != "open" {
		t.Fatalf("%v", set)
	}

	move, err := PrepareInvokeArgs("move", map[string]string{"destination": "archive/{{id}}"}, Row{ID: "items/a"})
	if err != nil {
		t.Fatal(err)
	}
	if move["source"] != "items/a" || move["destination"] != "archive/items/a" {
		t.Fatalf("%v", move)
	}
}

func TestEncodeViewWritesActions(t *testing.T) {
	got, err := EncodeView("todos", View{
		Query:   "open-todos",
		Present: Present{Kind: KindList},
		Actions: []Action{
			{Key: "d", Label: "done", Invoke: "update", Args: map[string]any{"trait": "todo", "value": "done"}, After: AfterExit},
			{Key: "t", Label: "todos", Open: &ActionOpen{Query: "trait:todo refs:{{id}}"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`[[views.todos.actions]]`,
		`key = "d"`,
		`invoke = "update"`,
		`args = { trait = "todo", value = "done" }`,
		`after = "exit"`,
		`open = { query = "trait:todo refs:{{id}}" }`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestKnownInvokeCommandsIncludesLiveSurface(t *testing.T) {
	for _, id := range []string{
		"outlinks", "trash_list", "resolve", "check", "vault_stats",
		"template_list", "template_write", "template_delete",
		"schema_template_list", "schema_template_get",
	} {
		if _, ok := KnownInvokeCommands[id]; !ok {
			t.Errorf("missing snapshot command %q", id)
		}
	}
}

func TestCheckKnownUsesLiveCatalog(t *testing.T) {
	path := writeTOML(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "out"
invoke = "outlinks_custom"
`)
	issues := Check(path)
	if len(issues) == 0 || !strings.Contains(issues[0].Message, `unknown command "outlinks_custom"`) {
		t.Fatalf("snapshot: %v", issues)
	}
	issues = CheckKnown(path, map[string]struct{}{"outlinks_custom": {}})
	for _, is := range issues {
		if strings.Contains(is.Message, "unknown command") {
			t.Fatalf("live catalog should accept outlinks_custom: %v", issues)
		}
	}
}

func TestValidateCommandsUsesLiveList(t *testing.T) {
	path := writeTOML(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "d"
label = "done"
invoke = "update"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if warns := f.ValidateCommands(map[string]struct{}{"update": {}}); len(warns) != 0 {
		t.Fatalf("%v", warns)
	}
	warns := f.ValidateCommands(map[string]struct{}{"set": {}})
	if len(warns) != 1 || !strings.Contains(warns[0], `unknown command "update"`) {
		t.Fatalf("%v", warns)
	}
}
