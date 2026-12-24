package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/api"
)

func TestExampleConfigLoads(t *testing.T) {
	f, err := Load(filepath.Join("..", "..", "examples", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Layouts["direct"]; !ok {
		t.Fatalf("missing layouts.direct: %v", f.LayoutNames())
	}
	leaves := f.Layouts["direct"].Leaves()
	if len(leaves) != 3 || leaves[0].Type != "item" || leaves[2].Query != "inbox" {
		t.Fatalf("%+v", leaves)
	}
}

func TestParseASCII(t *testing.T) {
	f, err := Parse("config.toml", "ascii = true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !f.ASCII {
		t.Fatal("ascii")
	}
}

func TestLoadMissingIsEmpty(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil || len(f.Views) != 0 || len(f.Layouts) != 0 {
		t.Fatalf("%v %+v", err, f)
	}
}

func TestLoadViewsAndLayouts(t *testing.T) {
	path := writeTOML(t, `
[views.projects]
type = "item"
kind = "board"
group_by = "state"
fields = ["state", "when"]

[views.by-when]
type = "item"
kind = "list"
fields = ["state", "when"]
sort = "when"

[views.open]
type = "item"
kind = "list"
filter = ".state==open"

[views.week]
type = "event"
kind = "date"
group_by = "when"
granularity = "week"

[views.inbox]
query = "inbox"
kind = "list"
sort = "label"

[views.tasks]
type = "task"
inputs = { item = "{{selected}}" }
kind = "list"

[layouts.workspace]
split = "row"
panels = [
  { view = "projects" },
  { view = "tasks", bind = "projects" },
]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v := f.Views["projects"]
	if v.Type != "item" || v.Query != "" || v.Kind != KindBoard || v.GroupBy != "state" {
		t.Fatalf("%+v", v)
	}
	spec := v.Spec("projects")
	if spec.Name != "projects" || spec.Kind != KindBoard {
		t.Fatalf("spec %+v", spec)
	}
	if f.Views["open"].Filter != ".state==open" {
		t.Fatalf("filter %+v", f.Views["open"])
	}
	if f.Views["week"].Granularity != GranWeek {
		t.Fatalf("%+v", f.Views["week"])
	}
	if f.Views["inbox"].Query != "inbox" || f.Views["inbox"].Type != "" {
		t.Fatalf("inbox %+v", f.Views["inbox"])
	}
	if f.Views["tasks"].Inputs["item"] != SelectedToken {
		t.Fatalf("inputs %+v", f.Views["tasks"].Inputs)
	}
	if f.ViewLine("projects") < 2 {
		t.Fatalf("line %d", f.ViewLine("projects"))
	}
	order := f.ViewsInOrder()
	if len(order) == 0 || order[0] != "projects" {
		t.Fatalf("config order first view %v, want projects", order)
	}
	ls := f.Layouts["workspace"]
	if ls.Split != SplitRow || len(ls.Leaves()) != 2 {
		t.Fatalf("%+v", ls)
	}
	if ls.Leaves()[1].Bind != "projects" {
		t.Fatalf("bind %+v", ls.Leaves())
	}
}

func TestViewsInOrderFollowsFileNotAlphabet(t *testing.T) {
	path := writeTOML(t, `
[views.zebra]
type = "person"
kind = "list"

[views.alpha]
type = "item"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got := f.ViewsInOrder()
	if len(got) != 2 || got[0] != "zebra" || got[1] != "alpha" {
		t.Fatalf("order %v", got)
	}
	alpha := f.ViewNames()
	if len(alpha) != 2 || alpha[0] != "alpha" {
		t.Fatalf("ViewNames still alphabetical: %v", alpha)
	}
}

func TestLoadNestedPanels(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
[views.c]
type = "item"
kind = "list"

[layouts.nested]
split = "row"
panels = [
  { view = "a" },
  { split = "col", panels = [
      { view = "b", bind = "a" },
      { view = "c", bind = "b" },
  ] },
]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	leaves := f.Layouts["nested"].Leaves()
	if len(leaves) != 3 || leaves[0].View != "a" || leaves[1].View != "b" || leaves[2].View != "c" {
		t.Fatalf("%+v", leaves)
	}
	if leaves[1].Bind != "a" || leaves[2].Bind != "b" {
		t.Fatalf("binds %+v", leaves)
	}
}

func TestLoadRejectsLegacyTypeLayouts(t *testing.T) {
	path := writeTOML(t, `
[[types.item.layouts]]
name = "Board"
kind = "board"
group_by = "state"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "[views.") || !strings.Contains(msg, "[layouts.") {
		t.Fatalf("want pointer at new shape, got %v", err)
	}
	if !strings.Contains(msg, ":") {
		t.Fatalf("want line number, got %v", err)
	}
}

func TestLoadRejectsLegacyQueryLayouts(t *testing.T) {
	path := writeTOML(t, `
[[queries.inbox.layouts]]
name = "Inbox"
kind = "list"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "[views.") {
		t.Fatalf("want pointer at new shape, got %v", err)
	}
}

func TestLoadRejectsLegacyViewsArray(t *testing.T) {
	path := writeTOML(t, `
[[views]]
name = "Projects"
type = "type:item"
kind = "board"
group_by = "state"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "[[views]]") || !strings.Contains(err.Error(), "[views.") {
		t.Fatalf("want views-removed pointer, got %v", err)
	}
}

func TestLoadRejectsLegacyLayoutEquals(t *testing.T) {
	path := writeTOML(t, `
[types.item]
layout = "board"
group_by = "state"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "[views.") {
		t.Fatalf("want pointer at new shape, got %v", err)
	}
}

func TestLoadRejectsNestedLayout(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
layout = { kind = "list" }
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), nestedLayoutRemoved) {
		t.Fatalf("want nested-layout-removed, got %v", err)
	}
}

func TestLoadRejectsNestedLayoutOnPanel(t *testing.T) {
	path := writeTOML(t, `
[layouts.ws]
split = "row"
panels = [ { type = "item", layout = { kind = "list" } } ]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), nestedLayoutRemoved) {
		t.Fatalf("want nested-layout-removed, got %v", err)
	}
}

func TestLoadRejectsBadKind(t *testing.T) {
	path := writeTOML(t, `
[views.x]
type = "item"
kind = "kanban"
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRejectsBoardWithoutGroupBy(t *testing.T) {
	path := writeTOML(t, `
[views.board]
type = "item"
kind = "board"
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadInlineTypeAndQueryPanels(t *testing.T) {
	path := writeTOML(t, `
[layouts.workspace]
split = "row"
panels = [
  { type = "item", id = "projects", kind = "board", group_by = "state" },
  { query = "inbox", bind = "projects", kind = "list" },
]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	leaves := f.Layouts["workspace"].Leaves()
	if len(leaves) != 2 {
		t.Fatalf("%+v", leaves)
	}
	if leaves[0].Type != "item" || leaves[0].LeafID() != "projects" || leaves[0].Kind != KindBoard {
		t.Fatalf("type panel %+v", leaves[0])
	}
	if leaves[1].Query != "inbox" || leaves[1].Bind != "projects" || leaves[1].Kind != KindList {
		t.Fatalf("query panel %+v", leaves[1])
	}
	if leaves[1].LeafID() != "query:inbox" {
		t.Fatalf("query id %q", leaves[1].LeafID())
	}
}

func TestLoadInlinePanelTypeAndQuery(t *testing.T) {
	path := writeTOML(t, `
[layouts.workspace]
split = "row"
panels = [
  { type = "item", query = "inbox", kind = "list" },
]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	leaves := f.Layouts["workspace"].Leaves()
	if len(leaves) != 1 {
		t.Fatalf("%+v", leaves)
	}
	if leaves[0].Type != "item" || leaves[0].Query != "inbox" || leaves[0].Kind != KindList {
		t.Fatalf("%+v", leaves[0])
	}
}

func TestLoadViewOverQueryWithBoard(t *testing.T) {
	path := writeTOML(t, `
[views.board]
query = "inbox"
kind = "board"
group_by = "state"

[views.when]
query = "inbox"
kind = "date"
group_by = "when"
granularity = "week"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Views["board"].Query != "inbox" || f.Views["board"].Kind != KindBoard {
		t.Fatalf("%+v", f.Views["board"])
	}
	if f.Views["when"].Kind != KindDate || f.Views["when"].Granularity != GranWeek {
		t.Fatalf("%+v", f.Views["when"])
	}
}

func TestLoadRejectsPanelTypeAndView(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[layouts.x]
split = "row"
panels = [ { view = "a", type = "item" } ]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "cannot mix") {
		t.Fatalf("%v", err)
	}
}

func TestLoadRejectsDuplicatePanelID(t *testing.T) {
	path := writeTOML(t, `
[layouts.x]
split = "row"
panels = [
  { type = "item", id = "same", kind = "list" },
  { query = "inbox", id = "same", kind = "list" },
]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "duplicate panel") {
		t.Fatalf("%v", err)
	}
}

func TestLoadInlineBindByID(t *testing.T) {
	path := writeTOML(t, `
[layouts.x]
split = "row"
panels = [
  { type = "item", name = "left", kind = "list" },
  { type = "task", inputs = { item = "{{selected}}" }, bind = "left", kind = "list" },
]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	leaves := f.Layouts["x"].Leaves()
	if leaves[0].LeafID() != "left" || leaves[1].Bind != "left" {
		t.Fatalf("%+v", leaves)
	}
	if leaves[1].Inputs["item"] != SelectedToken {
		t.Fatalf("inputs %+v", leaves[1].Inputs)
	}
}

func TestCheckAcceptsInlineLayoutPanels(t *testing.T) {
	path := writeTOML(t, `
[layouts.ws]
split = "row"
panels = [ { type = "item", kind = "list" } ]
`)
	if issues := Check(path); len(issues) != 0 {
		t.Fatalf("%+v", issues)
	}
}

func TestLoadRejectsUnknownViewInLayout(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[layouts.x]
split = "row"
panels = [ { view = "a" }, { view = "ghost" } ]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), `unknown view "ghost"`) {
		t.Fatalf("%v", err)
	}
}

func TestLoadRejectsBindToMissingPanel(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
[layouts.x]
split = "row"
panels = [ { view = "a" }, { view = "b", bind = "nope" } ]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not a panel") {
		t.Fatalf("%v", err)
	}
}

func TestLoadRejectsBindCycle(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
[layouts.x]
split = "row"
panels = [ { view = "a", bind = "b" }, { view = "b", bind = "a" } ]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("%v", err)
	}
}

func TestLoadRejectsDuplicateView(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[layouts.x]
split = "col"
panels = [ { view = "a" }, { view = "a" } ]
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("%v", err)
	}
}

func TestLoadTOMLErrorHasLine(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
layout = { kind = "list"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), ":") {
		t.Fatalf("want path:line, got %v", err)
	}
}

func TestValidateUnknownFields(t *testing.T) {
	f := &File{
		Views: map[string]View{
			"board": {Type: "item", Present: Present{Kind: KindBoard, GroupBy: "nope", Fields: []string{"state", "missing"}, Sort: "zzz"}},
			"ghost": {Type: "ghost", Present: Present{Kind: KindList}},
			"open":  {Query: "inbox", Present: Present{Kind: KindList, Fields: []string{"missing"}}},
			"gone":  {Query: "nope", Present: Present{Kind: KindList}},
			"trait": {Query: "priorities", Present: Present{Kind: KindList, Fields: []string{"missing"}}},
		},
	}
	schema := api.Schema{
		Types: map[string]api.TypeSchema{
			"item": {
				Name: "item",
				Fields: map[string]api.FieldSchema{
					"state": {Type: "enum", Values: []string{"a"}},
					"when":  {Type: "date"},
				},
			},
		},
		Queries: map[string]api.SavedQuery{
			"inbox":      {Name: "inbox", Query: "type:item"},
			"priorities": {Name: "priorities", Query: "trait:priority"},
		},
	}
	warns := f.Validate(schema)
	joined := strings.Join(warns, "\n")
	for _, want := range []string{
		`views.ghost: unknown type "ghost"`,
		`views.gone: unknown query "nope"`,
		`unknown group_by field "nope"`,
		`unknown fields entry "missing"`,
		`unknown sort field "zzz"`,
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in\n%s", want, joined)
		}
	}
	if !strings.Contains(joined, `views.open: unknown fields entry "missing"`) {
		t.Fatalf("query view without type still rejects unknown columns:\n%s", joined)
	}
	if !strings.Contains(joined, `views.trait: unknown fields entry "missing"`) {
		t.Fatalf("trait query should reject unknown columns against reserved names:\n%s", joined)
	}
}

func TestValidateQueryViewUsesDeclaredType(t *testing.T) {
	f := &File{
		Views: map[string]View{
			"open": {Type: "item", Query: "inbox", Present: Present{Kind: KindList, Fields: []string{"state", "nope"}}},
		},
	}
	schema := api.Schema{
		Types: map[string]api.TypeSchema{
			"item": {Name: "item", Fields: map[string]api.FieldSchema{"state": {Type: "enum", Values: []string{"a"}}}},
		},
		Queries: map[string]api.SavedQuery{
			"inbox": {Name: "inbox", Query: "type:item"},
		},
	}
	warns := f.Validate(schema)
	joined := strings.Join(warns, "\n")
	if strings.Contains(joined, `"state"`) {
		t.Fatalf("declared type should accept schema fields:\n%s", joined)
	}
	if !strings.Contains(joined, `unknown fields entry "nope"`) {
		t.Fatalf("declared type should reject unknown fields:\n%s", joined)
	}
}

func TestValidateReservedColumnsAndHide(t *testing.T) {
	f := &File{
		Views: map[string]View{
			"todos": {Query: "priorities", Present: Present{Kind: KindList, Hide: []string{"trait", "value"}}},
			"open":  {Type: "item", Present: Present{Kind: KindList, Fields: []string{"title", "id", "state"}}},
			"bad":   {Type: "item", Present: Present{Kind: KindList, Hide: []string{"nope"}}},
		},
	}
	schema := api.Schema{
		Types: map[string]api.TypeSchema{
			"item": {Name: "item", Fields: map[string]api.FieldSchema{
				"state": {Type: "enum", Values: []string{"a"}},
			}},
		},
		Queries: map[string]api.SavedQuery{
			"priorities": {Name: "priorities", Query: "trait:priority"},
		},
	}
	warns := f.Validate(schema)
	joined := strings.Join(warns, "\n")
	if strings.Contains(joined, "views.todos") || strings.Contains(joined, "views.open") {
		t.Fatalf("reserved names and schema fields should pass:\n%s", joined)
	}
	if !strings.Contains(joined, `views.bad: unknown hide entry "nope"`) {
		t.Fatalf("want unknown hide, got:\n%s", joined)
	}
}

func TestCheckReservedHideOK(t *testing.T) {
	path := writeTOML(t, `
[views.todos]
query = "open-todos"
kind = "list"
hide = ["trait", "value"]

[layouts.dash]
split = "row"
panels = [ { view = "todos" }, { query = "open-todos", kind = "list", hide = ["trait"] } ]
`)
	issues := Check(path)
	if len(issues) != 0 {
		t.Fatalf("%+v", issues)
	}
}

func TestPanelAsViewInheritsHide(t *testing.T) {
	views := map[string]View{
		"todos": {Query: "open-todos", Present: Present{Kind: KindList, Hide: []string{"trait", "value"}}},
	}
	p := Panel{View: "todos"}
	v := p.AsView(views)
	if len(v.Hide) != 2 || v.Hide[0] != "trait" || v.Hide[1] != "value" {
		t.Fatalf("%+v", v.Hide)
	}
}

func TestCheckEmptyAndInvalidColumns(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
fields = ["title", ""]

[views.b]
query = "open-todos"
kind = "list"
hide = ["trait name"]
`)
	issues := Check(path)
	joined := ""
	for _, is := range issues {
		joined += is.Message + "\n"
	}
	if !strings.Contains(joined, "empty fields entry") {
		t.Fatalf("want empty fields: %s", joined)
	}
	if !strings.Contains(joined, "invalid hide entry") {
		t.Fatalf("want invalid hide: %s", joined)
	}
}

func TestValidateBoardGroupByType(t *testing.T) {
	f := &File{Views: map[string]View{
		"board": {Type: "item", Present: Present{Kind: KindBoard, GroupBy: "when"}},
	}}
	schema := api.Schema{Types: map[string]api.TypeSchema{
		"item": {Name: "item", Fields: map[string]api.FieldSchema{
			"when": {Type: "date"},
		}},
	}}
	warns := f.Validate(schema)
	if len(warns) != 1 || !strings.Contains(warns[0], "not an enum or ref") {
		t.Fatalf("%v", warns)
	}
}

func TestUpsertViewWritesAndReplaces(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("# keep me\n[views.old]\ntype = \"item\"\nkind = \"list\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v := View{Type: "item", Present: Present{Kind: KindList, Fields: []string{"state"}, Sort: "when"}}
	if err := UpsertView(path, "saved", v); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	if !strings.Contains(s, "# keep me") || !strings.Contains(s, "[views.saved]") || !strings.Contains(s, "[views.old]") {
		t.Fatalf("%s", s)
	}
	v.Kind = KindBoard
	v.GroupBy = "state"
	if err := UpsertView(path, "saved", v); err != nil {
		t.Fatal(err)
	}
	body, _ = os.ReadFile(path)
	s = string(body)
	if strings.Count(s, "[views.saved]") != 1 {
		t.Fatalf("duplicate section:\n%s", s)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Views["saved"].Kind != KindBoard || f.Views["saved"].GroupBy != "state" {
		t.Fatalf("%+v", f.Views["saved"])
	}
}

func TestAddViewRefusesDuplicate(t *testing.T) {
	path := writeTOML(t, `[views.old]
type = "item"
kind = "list"
`)
	err := AddView(path, "old", View{Type: "item", Present: Present{Kind: KindList}})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("%v", err)
	}
}

func TestRemoveViewRefusesInUse(t *testing.T) {
	path := writeTOML(t, `
# keep
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
[layouts.ws]
split = "row"
panels = [ { view = "a" }, { view = "b" } ]
`)
	err := RemoveView(path, "a", false)
	var inUse *InUseError
	if err == nil || !errors.As(err, &inUse) {
		t.Fatalf("%v", err)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), "# keep") || !strings.Contains(string(body), "[views.a]") {
		t.Fatalf("file changed:\n%s", body)
	}
	if err := RemoveView(path, "a", true); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Views["a"]; ok {
		t.Fatal("view still present")
	}
	if !strings.Contains(string(mustRead(t, path)), "# keep") {
		t.Fatal("lost comment")
	}
	leaves := f.Layouts["ws"].Leaves()
	if len(leaves) != 1 || leaves[0].View != "b" {
		t.Fatalf("%+v", leaves)
	}
}

func TestRemoveViewForceDropsEmptyLayout(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
[layouts.only]
split = "row"
panels = [ { view = "a" } ]
`)
	if err := RemoveView(path, "a", true); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Layouts["only"]; ok {
		t.Fatal("empty layout should be removed")
	}
}

func TestAddLayoutAndRemove(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
kind = "list"
`)
	if err := AddLayout(path, "ws", Layout{Split: SplitRow, Panels: []Panel{{View: "a"}}}); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Layouts["ws"].Split != SplitRow || f.Layouts["ws"].Leaves()[0].View != "a" {
		t.Fatalf("%+v", f.Layouts["ws"])
	}
	if err := RemoveLayout(path, "ws"); err != nil {
		t.Fatal(err)
	}
	f, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Layouts["ws"]; ok {
		t.Fatal("layout still present")
	}
}

func TestCommitRefusesInvalid(t *testing.T) {
	path := writeTOML(t, `[views.a]
type = "item"
kind = "list"
`)
	err := AddLayout(path, "bad", Layout{Split: "row", Panels: []Panel{{View: "ghost"}}})
	if err == nil {
		t.Fatal("expected validation failure")
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Layouts["bad"]; ok {
		t.Fatal("wrote invalid layout")
	}
}

func TestCheckReportsLineNumbers(t *testing.T) {
	path := writeTOML(t, `
[views.board]
type = "item"
kind = "board"
[layouts.x]
split = "row"
panels = [ { view = "ghost" } ]
`)
	issues := Check(path)
	if len(issues) < 2 {
		t.Fatalf("%+v", issues)
	}
	joined := ""
	for _, is := range issues {
		if is.Line < 2 {
			t.Fatalf("want line, got %+v", is)
		}
		joined += is.Message
	}
	if !strings.Contains(joined, "group_by") || !strings.Contains(joined, "unknown view") {
		t.Fatalf("%s", joined)
	}
}

func TestCheckMissingIsOK(t *testing.T) {
	if issues := Check(filepath.Join(t.TempDir(), "nope.toml")); len(issues) != 0 {
		t.Fatalf("%+v", issues)
	}
}

func TestLoadRejectsViewSource(t *testing.T) {
	path := writeTOML(t, `
[views.projects]
source = "item"
kind = "list"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "source was removed") {
		t.Fatalf("want source-removed, got %v", err)
	}
	if !strings.Contains(msg, "type =") || !strings.Contains(msg, "query =") {
		t.Fatalf("want new format, got %v", err)
	}
	if !strings.Contains(msg, ":") {
		t.Fatalf("want line number, got %v", err)
	}
}

func TestLoadAllowsTypeAndQuery(t *testing.T) {
	path := writeTOML(t, `
[views.x]
type = "item"
query = "inbox"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v := f.Views["x"]
	if v.Type != "item" || v.Query != "inbox" || v.Kind != KindList {
		t.Fatalf("%+v", v)
	}
}

func TestLoadRejectsMissingTypeAndQuery(t *testing.T) {
	path := writeTOML(t, `
[views.x]
kind = "list"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "type or query is required") {
		t.Fatalf("%v", err)
	}
}

func TestLoadRejectsEmptyKind(t *testing.T) {
	path := writeTOML(t, `
[views.x]
type = "item"
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "kind is required") {
		t.Fatalf("%v", err)
	}
}

func TestLoadSortWeightLimitOverlay(t *testing.T) {
	path := writeTOML(t, `
[ui]
limit = 80

[views.by-when]
type = "item"
kind = "list"
sort = "when desc"
limit = 20

[views.inbox]
query = "inbox"
kind = "list"

[layouts.ws]
split = "row"
panels = [
  { view = "by-when", weight = 2, sort = "label" },
  { view = "inbox", limit = 5 },
]
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.UI.Limit != 80 {
		t.Fatalf("ui limit %d", f.UI.Limit)
	}
	v := f.Views["by-when"]
	if v.Sort != "when desc" || v.Limit != 20 {
		t.Fatalf("view %+v", v)
	}
	if f.QueryLimit(v.Present) != 20 {
		t.Fatalf("view query limit %d", f.QueryLimit(v.Present))
	}
	if f.QueryLimit(Present{}) != 80 {
		t.Fatalf("ui query limit %d", f.QueryLimit(Present{}))
	}
	leaves := f.Layouts["ws"].Leaves()
	if len(leaves) != 2 {
		t.Fatalf("%+v", leaves)
	}
	if PanelWeight(leaves[0]) != 2 || leaves[0].Sort != "label" {
		t.Fatalf("overlay %+v", leaves[0])
	}
	over := leaves[0].AsView(f.Views)
	if over.Sort != "label" || over.Kind != "list" || over.Limit != 20 {
		t.Fatalf("asview %+v", over)
	}
	side := leaves[1].AsView(f.Views)
	if side.Limit != 5 || side.Query != "inbox" {
		t.Fatalf("limit overlay %+v", side)
	}
}

func TestLoadRejectsBadSortAndWeight(t *testing.T) {
	_, err := Load(writeTOML(t, `
[views.x]
type = "item"
kind = "list"
sort = "when sideways"
`))
	if err == nil || !strings.Contains(err.Error(), `sort key "when sideways"`) {
		t.Fatalf("%v", err)
	}
	_, err = Load(writeTOML(t, `
[views.x]
type = "item"
kind = "list"
[layouts.ws]
split = "row"
panels = [ { view = "x", weight = -1 } ]
`))
	if err == nil || !strings.Contains(err.Error(), "weight") {
		t.Fatalf("%v", err)
	}
}

func TestEncodeLayoutWritesWeightAndOverlay(t *testing.T) {
	block, err := EncodeLayout("ws", Layout{
		Split: SplitRow,
		Panels: []Panel{
			{View: "x", Weight: 2, Present: Present{Sort: "when desc", Limit: 10}},
			{View: "y"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(block, "weight = 2") || !strings.Contains(block, `sort = "when desc"`) || !strings.Contains(block, "limit = 10") {
		t.Fatalf("%s", block)
	}
	if strings.Contains(block, `kind = "list"`) {
		t.Fatalf("overlay should not force kind:\n%s", block)
	}
}

func TestLoadUIThemeDensityPoll(t *testing.T) {
	path := writeTOML(t, `
[ui]
density = "comfortable"
poll_interval = "2s"
refresh_debounce = "100ms"
max_poll_backoff = "8s"
poll_timeout = "4s"
omit_types = ["section"]

[ui.theme]
accent = "#b45309"

[ui.theme.light]
text = "#111111"

[ui.theme.dark]
accent = "172"

[views.x]
type = "item"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.UI.Density != DensityComfortable {
		t.Fatalf("density %s", f.UI.Density)
	}
	if f.UI.Poll() != 2*time.Second || f.UI.Debounce() != 100*time.Millisecond {
		t.Fatalf("poll %v debounce %v", f.UI.Poll(), f.UI.Debounce())
	}
	if f.UI.Backoff() != 8*time.Second || f.UI.Timeout() != 4*time.Second {
		t.Fatalf("backoff %v timeout %v", f.UI.Backoff(), f.UI.Timeout())
	}
	if f.UI.RowStride() != 2 {
		t.Fatal("comfortable stride")
	}
	if f.UI.Theme.Accent != "#b45309" || f.UI.Theme.Light.Text != "#111111" || f.UI.Theme.Dark.Accent != "172" {
		t.Fatalf("%+v", f.UI.Theme)
	}
}

func TestLoadRejectsBadDensityAndPoll(t *testing.T) {
	_, err := Load(writeTOML(t, `
[ui]
density = "cozy"
[views.x]
type = "item"
kind = "list"
`))
	if err == nil || !strings.Contains(err.Error(), "density") {
		t.Fatalf("%v", err)
	}
	_, err = Load(writeTOML(t, `
[ui]
poll_interval = "nope"
[views.x]
type = "item"
kind = "list"
`))
	if err == nil || !strings.Contains(err.Error(), "poll_interval") {
		t.Fatalf("%v", err)
	}
}

func TestLoadOmitTypes(t *testing.T) {
	path := writeTOML(t, `
[ui]
omit_types = ["section", "section", ""]

[views.x]
type = "item"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.UI.OmitTypes) != 1 || f.UI.OmitTypes[0] != "section" {
		t.Fatalf("%v", f.UI.OmitTypes)
	}
	if !f.OmitsType("section") || f.OmitsType("item") {
		t.Fatal("omit_types filter")
	}
	got := f.FilterTypes([]string{"item", "section", "task"})
	if len(got) != 2 || got[0] != "item" || got[1] != "task" {
		t.Fatalf("%v", got)
	}
}

func TestLoadUILimit(t *testing.T) {
	path := writeTOML(t, `
[ui]
limit = 50
omit_types = ["section"]

[views.x]
type = "item"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.UI.Limit != 50 {
		t.Fatalf("limit %d", f.UI.Limit)
	}
	path = writeTOML(t, `
[ui]
limit = -1

[views.x]
type = "item"
kind = "list"
`)
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "limit must be >= 0") {
		t.Fatalf("got %v", err)
	}
}

func TestCheckReportsNestedLayout(t *testing.T) {
	path := writeTOML(t, `
[views.a]
type = "item"
layout = { kind = "list" }
`)
	issues := Check(path)
	if len(issues) == 0 {
		t.Fatal("expected issue")
	}
	joined := ""
	for _, is := range issues {
		if is.Line < 2 {
			t.Fatalf("want line, got %+v", is)
		}
		joined += is.Message
	}
	if !strings.Contains(joined, nestedLayoutRemoved) {
		t.Fatalf("%s", joined)
	}
}

func TestCheckReportsSourceRemoved(t *testing.T) {
	path := writeTOML(t, `
[views.projects]
source = "item"
kind = "list"
`)
	issues := Check(path)
	if len(issues) == 0 {
		t.Fatal("expected issue")
	}
	joined := ""
	for _, is := range issues {
		if is.Line < 2 {
			t.Fatalf("want line, got %+v", is)
		}
		joined += is.Message
	}
	if !strings.Contains(joined, "source was removed") {
		t.Fatalf("%s", joined)
	}
	if strings.Contains(joined, "type or query is required") {
		t.Fatalf("source error should replace missing type/query: %s", joined)
	}
}

func TestValidateIncludesLineNumbers(t *testing.T) {
	path := writeTOML(t, `
[views.ghost]
type = "ghost"
kind = "list"
`)
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	warns := f.Validate(api.Schema{Types: map[string]api.TypeSchema{}})
	if len(warns) != 1 {
		t.Fatalf("%v", warns)
	}
	if !strings.Contains(warns[0], ":") || !strings.Contains(warns[0], "unknown type") {
		t.Fatalf("want path:line unknown type, got %q", warns[0])
	}
}

func TestEncodeViewWritesTypeOrQuery(t *testing.T) {
	got, err := EncodeView("projects", View{Type: "item", Present: Present{Kind: KindList}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `type = "item"`) || !strings.Contains(got, `kind = "list"`) {
		t.Fatalf("%s", got)
	}
	if strings.Contains(got, "source") || strings.Contains(got, "query") || strings.Contains(got, "layout =") {
		t.Fatalf("%s", got)
	}
	got, err = EncodeView("inbox", View{Query: "inbox", Present: Present{Kind: KindList}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `query = "inbox"`) || !strings.Contains(got, `kind = "list"`) {
		t.Fatalf("%s", got)
	}
	if strings.Contains(got, "source") || strings.Contains(got, "type =") || strings.Contains(got, "layout =") {
		t.Fatalf("%s", got)
	}
	got, err = EncodeView("typed", View{Type: "item", Query: "inbox", Present: Present{Kind: KindList}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `type = "item"`) || !strings.Contains(got, `query = "inbox"`) {
		t.Fatalf("%s", got)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSubstituteSelected(t *testing.T) {
	if got := SubstituteSelected("type:task .item=="+SelectedToken, "items/a"); got != "type:task .item==items/a" {
		t.Fatal(got)
	}
}

func writeTOML(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
