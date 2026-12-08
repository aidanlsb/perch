package ui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

const actionCfg = `
[views.todos]
query = "open-todos"
kind = "list"

[[views.todos.actions]]
key = "d"
label = "done"
invoke = "update"
args = { trait = "todo", value = "done" }

[[views.todos.actions]]
key = "x"
label = "done and quit"
invoke = "update"
args = { trait = "todo", value = "done" }
after = "exit"

[[views.todos.actions]]
key = "n"
label = "done stay"
invoke = "update"
args = { trait = "todo", value = "done" }
after = "none"

[[views.todos.actions]]
key = "t"
label = "open project"
open = { view = "projects" }

[views.projects]
type = "project"
kind = "board"
group_by = "status"

[[views.projects.actions]]
key = "o"
label = "active"
invoke = "set"
args = { status = "active" }

[[views.projects.actions]]
key = "i"
label = "idea"
invoke = "set"
args = { status = "idea" }

[[views.projects.actions]]
key = "t"
label = "open todos"
open = { query = "trait:todo refs:{{id}}" }

[layouts.dash]
split = "row"
panels = [ { view = "todos" } ]
`

func actionFile(t *testing.T) *config.File {
	t.Helper()
	f, err := config.Parse("config.toml", actionCfg)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func loadTodos(t *testing.T) (Model, *mutLog) {
	t.Helper()
	srv, log := newMutServer(t)
	m := NewModel(Options{Config: actionFile(t)})
	sch := sampleSchema()
	sch.Queries = map[string]api.SavedQuery{
		"open-todos": {Name: "open-todos", Query: "trait:todo"},
	}
	m, _ = m.update(schemaMsg{schema: ptrSchema(sch)})
	m.client = api.NewClient(srv.URL, "t")
	m, _ = m.loadNamedView("todos")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "todo", queryKind: "trait",
		objects: []api.Object{
			{
				ID: "notes/a.md:trait:0", Kind: "trait", Type: "todo",
				Fields:   map[string]any{"trait_type": "todo", "value": "true"},
				ObjectID: "notes/a", FilePath: "notes/a.md", Line: 3,
			},
			{
				ID: "notes/b.md:trait:1", Kind: "trait", Type: "todo",
				Fields:   map[string]any{"trait_type": "todo", "value": "true"},
				ObjectID: "notes/b", FilePath: "notes/b.md", Line: 4,
			},
		},
	})
	focusMain(&m)
	return m, log
}

func TestCustomInvokeSingle(t *testing.T) {
	m, log := loadTodos(t)
	m, cmd := m.update(key("d"))
	if cmd == nil {
		t.Fatal("expected invoke")
	}
	m = flushMut(t, m, cmd)
	if m.overlay != overlayNone {
		t.Fatalf("overlay %v", m.overlay)
	}
	got := log.last("update")
	if got.Args["ref"] != "notes/a.md:trait:0" || got.Args["trait"] != "todo" || got.Args["value"] != "done" {
		t.Fatalf("update %+v", got.Args)
	}
	if log.count("update") != 1 {
		t.Fatalf("calls %d", log.count("update"))
	}
}

func TestCustomInvokeMultiConfirmsOnce(t *testing.T) {
	m, log := loadTodos(t)
	m, _ = m.update(key("ctrl+a"))
	if m.p().markCount() != 2 {
		t.Fatalf("marks %d", m.p().markCount())
	}
	m, cmd := m.update(key("d"))
	if cmd != nil {
		t.Fatal("multi should confirm first")
	}
	if m.overlay != overlayConfirm {
		t.Fatalf("overlay %v", m.overlay)
	}
	if !strings.Contains(m.mut.confirmText, "done on 2 objects") {
		t.Fatalf("confirm %q", m.mut.confirmText)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("update") != 1 {
		t.Fatalf("bulk updates %d", log.count("update"))
	}
	got := log.last("update")
	if got.Args["trait"] != "todo" || got.Args["value"] != "done" || got.Args["confirm"] != true {
		t.Fatalf("bulk args %+v", got.Args)
	}
	ids := map[string]bool{}
	switch raw := got.Args["trait_ids"].(type) {
	case []any:
		for _, v := range raw {
			s, _ := v.(string)
			ids[s] = true
		}
	case []string:
		for _, s := range raw {
			ids[s] = true
		}
	}
	if !ids["notes/a.md:trait:0"] || !ids["notes/b.md:trait:1"] {
		t.Fatalf("ids %v args %+v", ids, got.Args)
	}
}

func TestCustomAfterExitAndNone(t *testing.T) {
	m, _ := loadTodos(t)
	m, cmd := m.update(key("x"))
	_, next := m.update(cmd())
	if next == nil {
		t.Fatal("expected quit")
	}
	if _, ok := next().(tea.QuitMsg); !ok {
		t.Fatalf("after=exit want QuitMsg, got %T", next())
	}

	m, _ = loadTodos(t)
	m, cmd = m.update(key("n"))
	_, next = m.update(cmd())
	if next != nil {
		t.Fatalf("after=none should not refresh, got %T", next)
	}
}

func TestCustomOpenQueryUsesCursorNotSelection(t *testing.T) {
	m, _ := loadTodos(t)
	m, _ = m.loadNamedView("projects")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "project",
		objects: []api.Object{
			{ID: "projects/a", Title: "Alpha", Type: "project", Fields: map[string]any{"status": "active"}},
			{ID: "projects/b", Title: "Beta", Type: "project", Fields: map[string]any{"status": "idea"}},
		},
	})
	focusMain(&m)
	if !m.p().selectID("projects/a") {
		t.Fatal("select a")
	}
	cur := m.p().selectedRowID()
	m, _ = m.update(key("ctrl+a"))
	if m.p().selectedRowID() != cur {
		t.Fatalf("ctrl-a moved cursor %s -> %s", cur, m.p().selectedRowID())
	}
	m, _ = m.update(key("t"))
	got := m.p().sourceRQL + m.p().sourceQuery + m.p().sourceBase
	if !strings.Contains(got, "trait:todo refs:"+cur) {
		t.Fatalf("open query used %q, want cursor id %s", got, cur)
	}
	if cur != "projects/b" && strings.Contains(got, "projects/b") {
		t.Fatalf("open should ignore selection, got %q", got)
	}
}

func TestCustomOpenView(t *testing.T) {
	m, _ := loadTodos(t)
	m, _ = m.update(key("t"))
	if m.currentView != "projects" {
		t.Fatalf("currentView %q", m.currentView)
	}
}

func TestCustomKeyRunsViewAction(t *testing.T) {
	m, log := loadTodos(t)
	m, _ = m.loadNamedView("projects")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "project",
		objects: []api.Object{
			{ID: "projects/a", Title: "Alpha", Type: "project", Fields: map[string]any{"status": "active"}},
		},
	})
	focusMain(&m)
	if !m.p().selectID("projects/a") {
		t.Fatal("select a")
	}
	m, cmd := m.update(key("i"))
	if m.overlay == overlayPicker {
		t.Fatal("i should not open the field picker in this view")
	}
	if cmd == nil {
		t.Fatalf("expected set invoke, overlay=%v status=%q", m.overlay, m.status)
	}
	m = flushMut(t, m, cmd)
	got := log.last("set")
	fj, _ := got.Args["fields-json"].(map[string]any)
	if got.Args["reference"] != "projects/a" || fj["status"] != "idea" {
		t.Fatalf("set %+v", got.Args)
	}
}

func TestSpaceAListsViewActionsFirst(t *testing.T) {
	m, _ := loadTodos(t)
	m, _ = pressLeader(m, "a")
	if m.overlay != overlayPicker || m.pickerKind != pickerActions {
		t.Fatalf("overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	if len(m.pickerAll) < 2 || m.pickerAll[0].ID != customActionPrefix+"d" {
		t.Fatalf("first item %+v", m.pickerAll)
	}
	if m.pickerAll[0].Label != "done" {
		t.Fatalf("label %q", m.pickerAll[0].Label)
	}
}

func TestHelpAndFooterListViewActions(t *testing.T) {
	m, _ := loadTodos(t)
	m.width, m.height = 100, 48
	foot := footerKeys(m)
	if !strings.Contains(foot, "d done") {
		t.Fatalf("footer %q", foot)
	}
	m, _ = m.update(key("?"))
	out := m.View()
	if !strings.Contains(out, "this view") || !strings.Contains(out, "done") {
		t.Fatalf("help missing view actions:\n%s", out)
	}
}

func TestLayoutPanelInheritsViewActions(t *testing.T) {
	m, log := loadTodos(t)
	m, _ = m.loadNamedLayout("dash")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "todo", queryKind: "trait",
		objects: []api.Object{
			{
				ID: "notes/a.md:trait:0", Kind: "trait", Type: "todo",
				Fields: map[string]any{"trait_type": "todo", "value": "true"},
			},
		},
	})
	focusMain(&m)
	if m.p().viewName != "todos" {
		t.Fatalf("viewName %q", m.p().viewName)
	}
	m, cmd := m.update(key("d"))
	m = flushMut(t, m, cmd)
	if log.last("update").Args["ref"] != "notes/a.md:trait:0" {
		t.Fatalf("%+v", log.last("update"))
	}
}

func TestCustomPartialFailureReports(t *testing.T) {
	log := &mutLog{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && r.URL.Path == "/v1/invoke" {
			body, _ := io.ReadAll(r.Body)
			var req invokeCall
			_ = json.Unmarshal(body, &req)
			if req.Command == "update" {
				log.add(req)
				id, _ := req.Args["ref"].(string)
				if strings.Contains(id, "/b") {
					writeErr(w, "NO", "blocked")
					return
				}
				writeOK(w, map[string]any{"action": "update-trait", "items": []any{map[string]any{
					"id": id, "new_value": req.Args["value"], "status": "modified",
				}}, "total": 1, "modified": 1})
				return
			}
			handleReadInvoke(w, req)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	m := NewModel(Options{Config: actionFile(t)})
	sch := sampleSchema()
	sch.Queries = map[string]api.SavedQuery{"open-todos": {Name: "open-todos", Query: "trait:todo"}}
	m, _ = m.update(schemaMsg{schema: ptrSchema(sch)})
	m.client = api.NewClient(srv.URL, "t")
	m, _ = m.loadNamedView("todos")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id,
		objects: []api.Object{
			{ID: "notes/a", Fields: map[string]any{"value": "true"}},
			{ID: "notes/b", Fields: map[string]any{"value": "true"}},
		},
	})
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	m, _ = m.update(key("d"))
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("update") != 2 {
		t.Fatalf("calls %d", log.count("update"))
	}
	if m.overlay != overlayConfirm || !strings.Contains(m.mut.confirmText, "blocked") {
		t.Fatalf("partial fail overlay=%v text=%q", m.overlay, m.mut.confirmText)
	}
}

const dueActionCfg = actionCfg + `
[[views.todos.actions]]
key = "D"
label = "due"
invoke = "update"
args = { trait = "due", value = "{{input.date}}" }
inputs = [ { name = "date", schema = "trait:due", prompt = "Due date" } ]
`

func loadTodosDue(t *testing.T) (Model, *mutLog) {
	t.Helper()
	f, err := config.Parse("config.toml", dueActionCfg)
	if err != nil {
		t.Fatal(err)
	}
	srv, log := newMutServer(t)
	m := NewModel(Options{Config: f})
	sch := sampleSchema()
	sch.Queries = map[string]api.SavedQuery{
		"open-todos": {Name: "open-todos", Query: "trait:todo"},
	}
	if sch.Traits == nil {
		sch.Traits = map[string]api.TraitSchema{}
	}
	sch.Traits["todo"] = api.TraitSchema{Name: "todo", Type: "bool"}
	sch.Traits["due"] = api.TraitSchema{Name: "due", Type: "date"}
	m, _ = m.update(schemaMsg{schema: ptrSchema(sch)})
	m.client = api.NewClient(srv.URL, "t")
	m.daily = &api.DailyInfo{TodayID: "2026-12-06", TodayExists: true}
	m, _ = m.loadNamedView("todos")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "todo", queryKind: "trait",
		objects: []api.Object{
			{
				ID: "notes/a.md:trait:0", Kind: "trait", Type: "todo",
				Fields:   map[string]any{"trait_type": "todo", "value": "true"},
				ObjectID: "notes/a", FilePath: "notes/a.md", Line: 3,
			},
			{
				ID: "notes/b.md:trait:1", Kind: "trait", Type: "todo",
				Fields:   map[string]any{"trait_type": "todo", "value": "true"},
				ObjectID: "notes/b", FilePath: "notes/b.md", Line: 4,
			},
		},
	})
	focusMain(&m)
	return m, log
}

func TestActionInputDatePickerThenInvoke(t *testing.T) {
	m, log := loadTodosDue(t)
	m, cmd := m.update(key("D"))
	if cmd != nil {
		t.Fatal("date picker is local")
	}
	if m.overlay != overlayDate || m.datePurpose != "input" {
		t.Fatalf("overlay=%v purpose=%s", m.overlay, m.datePurpose)
	}
	if m.dateCur != "2026-12-06" {
		t.Fatalf("date %s", m.dateCur)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got := log.last("update")
	if got.Args["ref"] != "notes/a.md:trait:0" || got.Args["trait"] != "due" || got.Args["value"] != "2026-12-06" {
		t.Fatalf("update %+v", got.Args)
	}
	if log.count("update") != 1 {
		t.Fatalf("calls %d", log.count("update"))
	}
}

func TestActionInputOnceThenMultiInvoke(t *testing.T) {
	m, log := loadTodosDue(t)
	m, _ = m.update(key("ctrl+a"))
	if m.p().markCount() != 2 {
		t.Fatalf("marks %d", m.p().markCount())
	}
	m, _ = m.update(key("D"))
	if m.overlay != overlayDate {
		t.Fatalf("overlay %v", m.overlay)
	}
	m, cmd := m.update(key("+"))
	if cmd != nil {
		t.Fatal("typing is local")
	}
	m, _ = m.update(key("3"))
	m, _ = m.update(key("d"))
	if m.dateCur != "2026-12-09" {
		t.Fatalf("typed +3d = %s err=%s", m.dateCur, m.datePick.err)
	}
	m, _ = m.update(key("enter"))
	if m.overlay != overlayConfirm {
		t.Fatalf("multi should confirm, overlay=%v", m.overlay)
	}
	if log.count("update") != 0 {
		t.Fatal("should not invoke before confirm")
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("update") != 1 {
		t.Fatalf("bulk update %d", log.count("update"))
	}
	got := log.last("update")
	if got.Args["trait"] != "due" || got.Args["value"] != "2026-12-09" || got.Args["confirm"] != true {
		t.Fatalf("bulk %+v", got.Args)
	}
	seen := map[string]bool{}
	switch raw := got.Args["trait_ids"].(type) {
	case []any:
		for _, v := range raw {
			s, _ := v.(string)
			seen[s] = true
		}
	case []string:
		for _, s := range raw {
			seen[s] = true
		}
	}
	if !seen["notes/a.md:trait:0"] || !seen["notes/b.md:trait:1"] {
		t.Fatalf("ids %v args %+v", seen, got.Args)
	}
}

func TestActionInputEscCancels(t *testing.T) {
	m, log := loadTodosDue(t)
	m, _ = m.update(key("D"))
	if m.overlay != overlayDate {
		t.Fatalf("overlay %v", m.overlay)
	}
	m, cmd := m.update(key("esc"))
	if cmd != nil {
		t.Fatal("esc should not invoke")
	}
	if m.overlay != overlayNone || m.mut.kind != mutNone {
		t.Fatalf("overlay=%v mut=%s", m.overlay, m.mut.kind)
	}
	if log.count("update") != 0 {
		t.Fatalf("writes %d", log.count("update"))
	}
}
