package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

type invokeCall struct {
	Command string
	Args    map[string]any
}

type mutLog struct {
	mu    sync.Mutex
	calls []invokeCall
}

func (l *mutLog) add(c invokeCall) {
	l.mu.Lock()
	l.calls = append(l.calls, c)
	l.mu.Unlock()
}

func (l *mutLog) last(cmd string) invokeCall {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := len(l.calls) - 1; i >= 0; i-- {
		if l.calls[i].Command == cmd {
			return l.calls[i]
		}
	}
	return invokeCall{}
}

func (l *mutLog) count(cmd string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, c := range l.calls {
		if c.Command == cmd {
			n++
		}
	}
	return n
}

func newMutServer(t *testing.T) (*httptest.Server, *mutLog) {
	t.Helper()
	log := &mutLog{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/session":
			writeOK(w, map[string]any{
				"api_version": "1", "vault_path": "/vault",
				"editor": "code", "editor_mode": "gui",
				"revision": map[string]any{"generation": "g1", "counter": 1},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/revision":
			writeOK(w, map[string]any{"generation": "g1", "counter": 1})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/schema":
			writeOK(w, map[string]any{
				"version": 1,
				"types": map[string]any{
					"project": map[string]any{
						"name": "project", "name_field": "name",
						"fields": map[string]any{
							"name":   map[string]any{"type": "string"},
							"status": map[string]any{"type": "enum", "values": []string{"idea", "active", "done"}},
							"due":    map[string]any{"type": "date"},
							"owner":  map[string]any{"type": "ref", "target": "person"},
						},
					},
					"person": map[string]any{
						"name": "person", "name_field": "name",
						"fields": map[string]any{"name": map[string]any{"type": "string"}},
					},
				},
				"traits": map[string]any{
					"done":     map[string]any{"name": "done", "type": "bool"},
					"due":      map[string]any{"name": "due", "type": "date"},
					"priority": map[string]any{"name": "priority", "type": "enum", "values": []string{"low", "high"}},
					"mood":     map[string]any{"name": "mood", "type": "enum", "values": []string{"a", "b", "c"}},
				},
				"queries": map[string]any{},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/invoke":
			body, _ := io.ReadAll(r.Body)
			var req invokeCall
			_ = json.Unmarshal(body, &req)
			switch req.Command {
			case "query", "objects", "query_saved_list", "read", "search", "date":
				handleReadInvoke(w, req)
			default:
				log.add(req)
				handleMutInvoke(w, req)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, log
}

func handleReadInvoke(w http.ResponseWriter, req invokeCall) {
	switch req.Command {
	case "query_saved_list":
		writeOK(w, map[string]any{"queries": []any{}})
	case "objects":
		writeOK(w, map[string]any{"items": []any{}, "total": 0, "returned": 0, "has_more": false})
	case "query":
		writeOK(w, map[string]any{
			"query_kind": "object", "type": "project",
			"items": []any{map[string]any{
				"id": "projects/a", "type": "project",
				"fields":    map[string]any{"name": "Alpha", "status": "active", "due": "2026-10-01"},
				"file_path": "projects/a.md",
			}},
			"total": 1, "returned": 1, "has_more": false,
		})
	case "read":
		ref, _ := req.Args["reference"].(string)
		writeOK(w, map[string]any{
			"object_id": ref, "path": ref + ".md", "content": "body\n",
			"links": []any{}, "backlinks": []any{}, "references": []any{},
		})
	case "date":
		date, _ := req.Args["date"].(string)
		writeOK(w, map[string]any{
			"date": date, "daily_note_id": date, "daily_path": "daily/" + date + ".md",
			"daily_exists": false,
		})
	default:
		writeOK(w, map[string]any{})
	}
}

func argIDs(args map[string]any, key string) []any {
	raw, _ := args[key].([]any)
	return raw
}

func writeBulk(w http.ResponseWriter, action, status string, ids []any, confirm bool, extra map[string]any) {
	items := make([]any, 0, len(ids))
	for _, v := range ids {
		id, _ := v.(string)
		if confirm {
			items = append(items, map[string]any{"id": id, "status": status})
		} else {
			items = append(items, map[string]any{"id": id, "action": action})
		}
	}
	if !confirm {
		writeBulkPreview(w, action, ids, extra, "")
		return
	}
	payload := map[string]any{
		"ok": true, "action": action, "total": len(ids), "errors": 0, "skipped": 0, "items": items,
	}
	payload[status] = len(ids)
	for k, v := range extra {
		payload[k] = v
	}
	writeOK(w, payload)
}

func writeBulkPreview(w http.ResponseWriter, action string, ids []any, extra map[string]any, details string) {
	items := make([]any, 0, len(ids))
	for _, v := range ids {
		id, _ := v.(string)
		row := map[string]any{"id": id, "action": action}
		if details != "" {
			row["details"] = details
		}
		items = append(items, row)
	}
	payload := map[string]any{
		"preview": true, "action": action, "total": len(ids), "items": items, "skipped": []any{},
	}
	for k, v := range extra {
		payload[k] = v
	}
	writeOK(w, payload)
}

func handleMutInvoke(w http.ResponseWriter, req invokeCall) {
	switch req.Command {
	case "set":
		if refs := argIDs(req.Args, "references"); len(refs) > 0 {
			writeBulk(w, "set", "modified", refs, req.Args["confirm"] == true, nil)
			return
		}
		writeOK(w, map[string]any{"file": "a.md", "object_id": "projects/a", "type": "project",
			"updated_fields": req.Args["fields-json"], "previous_fields": map[string]any{}})
	case "unset":
		writeOK(w, map[string]any{"file": "a.md", "object_id": "projects/a", "type": "project",
			"removed_fields": map[string]any{}, "missing_fields": []any{}, "modified": true})
	case "update":
		var items []any
		if ids, ok := req.Args["trait_ids"].([]any); ok && len(ids) > 0 {
			for _, v := range ids {
				id, _ := v.(string)
				items = append(items, map[string]any{
					"id": id, "new_value": req.Args["value"], "status": "modified",
				})
			}
		} else {
			id, _ := req.Args["ref"].(string)
			items = append(items, map[string]any{
				"id": id, "new_value": req.Args["value"], "status": "modified",
			})
		}
		writeOK(w, map[string]any{"action": "update-trait", "items": items, "total": len(items), "modified": len(items)})
	case "new":
		title, _ := req.Args["title"].(string)
		writeOK(w, map[string]any{"id": "projects/new", "file": "projects/new.md", "title": title, "type": req.Args["type"]})
	case "daily":
		date, _ := req.Args["date"].(string)
		writeOK(w, map[string]any{"id": date, "file": "daily/" + date + ".md", "date": date, "created": true, "opened": false})
	case "add":
		writeOK(w, map[string]any{"file": "inbox.md", "line": 3, "content": req.Args["text"]})
	case "delete":
		if refs := argIDs(req.Args, "references"); len(refs) > 0 {
			extra := map[string]any{"behavior": "trash"}
			if req.Args["confirm"] != true {
				writeBulkPreview(w, "delete", refs, extra, "⚠ referenced by 2 objects")
				return
			}
			writeBulk(w, "delete", "deleted", refs, true, extra)
			return
		}
		dry, _ := req.Args["dry-run"].(bool)
		if dry {
			writeOK(w, map[string]any{"preview": true, "object_id": req.Args["reference"], "behavior": "trash",
				"trash_dir": ".trash", "backlinks": []any{"x", "y"}})
			return
		}
		writeOK(w, map[string]any{"deleted": req.Args["reference"], "behavior": "trash", "trash_path": ".trash/a.md"})
	case "move":
		if ids := argIDs(req.Args, "object_ids"); len(ids) > 0 {
			extra := map[string]any{"destination": req.Args["destination"]}
			if req.Args["confirm"] != true {
				writeBulkPreview(w, "move", ids, extra, "")
				return
			}
			writeBulk(w, "move", "moved", ids, true, extra)
			return
		}
		dry, _ := req.Args["dry-run"].(bool)
		if dry {
			writeOK(w, map[string]any{"source": req.Args["source"], "destination": req.Args["destination"],
				"updated_refs": []any{"a"}, "needs_confirm": false})
			return
		}
		writeOK(w, map[string]any{"source": req.Args["source"], "destination": req.Args["destination"],
			"updated_refs": []any{"a"}})
	case "reclassify":
		if refs := argIDs(req.Args, "references"); len(refs) > 0 {
			confirm, _ := req.Args["confirm"].(bool)
			force, _ := req.Args["force"].(bool)
			items := make([]any, 0, len(refs))
			for _, v := range refs {
				id, _ := v.(string)
				if !confirm || !force {
					items = append(items, map[string]any{
						"id": id, "action": "reclassify", "needs_confirm": true,
						"dropped_fields": []any{"status"}, "reason": "fields dropped",
					})
					continue
				}
				items = append(items, map[string]any{"id": id, "status": "reclassified", "dropped_fields": []any{"status"}})
			}
			if !confirm || !force {
				writeOK(w, map[string]any{
					"preview": true, "action": "reclassify", "new_type": req.Args["new-type"],
					"total": len(refs), "items": items, "skipped": []any{},
				})
				return
			}
			writeOK(w, map[string]any{
				"ok": true, "action": "reclassify", "new_type": req.Args["new-type"],
				"total": len(refs), "reclassified": len(refs), "errors": 0, "skipped": 0, "items": items,
			})
			return
		}
		force, _ := req.Args["force"].(bool)
		if !force {
			writeOK(w, map[string]any{"object_id": req.Args["reference"], "old_type": "project", "new_type": req.Args["new-type"],
				"dropped_fields": []any{"status"}, "needs_confirm": true, "reason": "fields dropped"})
			return
		}
		writeOK(w, map[string]any{"object_id": req.Args["reference"], "old_type": "project", "new_type": req.Args["new-type"],
			"moved": true, "needs_confirm": false, "dropped_fields": []any{"status"}})
	case "query_saved_set":
		writeOK(w, map[string]any{"name": req.Args["name"], "query": req.Args["query_string"], "status": "created"})
	case "schema_add_type":
		writeOK(w, map[string]any{"name": req.Args["name"]})
	case "schema_add_field":
		writeOK(w, map[string]any{"field": req.Args["field_name"]})
	case "schema_add_trait":
		writeOK(w, map[string]any{"name": req.Args["name"]})
	case "schema_rename_type", "schema_rename_field":
		confirm, _ := req.Args["confirm"].(bool)
		writeOK(w, map[string]any{"preview": !confirm, "total_changes": 2, "files_to_move": 1})
	case "schema_remove_type":
		writeOK(w, map[string]any{"removed": req.Args["name"], "name": req.Args["name"]})
	case "schema_remove_field":
		writeOK(w, map[string]any{"removed": req.Args["field_name"], "type": req.Args["type_name"], "field": req.Args["field_name"]})
	case "schema_remove_trait":
		writeOK(w, map[string]any{"removed": req.Args["name"], "name": req.Args["name"]})
	case "query_saved_remove":
		writeOK(w, map[string]any{"name": req.Args["name"], "removed": true})
	case "trash_list":
		writeOK(w, map[string]any{
			"items": []any{map[string]any{
				"reference": "projects/a", "trash_path": ".trash/a.md",
				"restore_path": "projects/a.md", "kind": "markdown",
			}},
			"total": 1, "trash_dir": ".trash", "deletion_behavior": "trash",
		})
	case "restore":
		confirm, _ := req.Args["confirm"].(bool)
		ref, _ := req.Args["reference"].(string)
		out := map[string]any{
			"preview": !confirm, "reference": ref,
			"trash_path": ".trash/a.md", "restore_path": "projects/a.md", "kind": "markdown",
		}
		if confirm {
			out["restored"] = "projects/a.md"
		}
		writeOK(w, out)
	default:
		writeErr(w, "NO", req.Command)
	}
}

func loadMutBrowse(t *testing.T) (Model, *mutLog) {
	t.Helper()
	srv, log := newMutServer(t)
	m := loadBrowse(t)
	m.client = api.NewClient(srv.URL, "t")
	m.schema.Traits = map[string]api.TraitSchema{
		"done":     {Name: "done", Type: "bool"},
		"due":      {Name: "due", Type: "date"},
		"priority": {Name: "priority", Type: "enum", Values: []string{"low", "high"}},
		"mood":     {Name: "mood", Type: "enum", Values: []string{"a", "b", "c"}},
	}
	m.mergeNotes([]api.Object{
		{ID: "people/x", Title: "X", Type: "person"},
		{ID: "projects/a", Title: "Alpha", Type: "project"},
	})
	return m, log
}

func flushMut(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	m, _ = m.update(cmd())
	return m
}

func pickByID(m *Model, id string) {
	for i, it := range m.pickerHit {
		if it.ID == id || it.Label == id {
			m.pickerCur = i
			return
		}
	}
}

func TestSetFieldEnum(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.update(key("s"))
	if m.overlay != overlayPicker || m.pickerKind != pickerFields {
		t.Fatalf("field picker overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "status")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayPicker || m.pickerKind != pickerValues {
		t.Fatalf("enum overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "done")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got := log.last("set")
	if got.Command != "set" {
		t.Fatalf("calls %+v", log.calls)
	}
	fj, _ := got.Args["fields-json"].(map[string]any)
	if got.Args["reference"] != "projects/a" || fj["status"] != "done" {
		t.Fatalf("set args %+v", got.Args)
	}
}

func TestUnsetOptionalDateField(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.update(key("s"))
	pickByID(&m, "due")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayDate || m.datePurpose != "value" {
		t.Fatalf("date widget overlay=%v purpose=%s", m.overlay, m.datePurpose)
	}
	m, cmd := m.update(key("ctrl+d"))
	m = flushMut(t, m, cmd)
	got := log.last("unset")
	fields, _ := got.Args["fields"].([]any)
	if got.Command != "unset" || len(fields) != 1 || fields[0] != "due" {
		t.Fatalf("unset %+v", got.Args)
	}
}

func TestTraitToggleX(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m.p().objects = []api.Object{{
		ID: "notes/x.md:trait:0", Kind: "trait", Type: "done",
		Fields:   map[string]any{"trait_type": "done", "value": "false"},
		ObjectID: "notes/x",
	}}
	m.p().applyFilterAndGroup(api.TypeSchema{})
	m, cmd := m.update(key("x"))
	m = flushMut(t, m, cmd)
	got := log.last("update")
	if got.Args["ref"] != "notes/x.md:trait:0" || got.Args["trait"] != "done" || got.Args["value"] != "true" {
		t.Fatalf("update %+v", got.Args)
	}
}

func TestTraitEnumTwoToggleAndManyPicker(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m.p().objects = []api.Object{{
		ID: "notes/x.md:trait:1", Kind: "trait",
		Fields: map[string]any{"trait_type": "priority", "value": "low"},
	}}
	m.p().applyFilterAndGroup(api.TypeSchema{})
	m, cmd := m.update(key("x"))
	m = flushMut(t, m, cmd)
	if log.last("update").Args["value"] != "high" {
		t.Fatalf("priority toggle %+v", log.last("update").Args)
	}

	m.p().objects = []api.Object{{
		ID: "notes/x.md:trait:2", Kind: "trait",
		Fields: map[string]any{"trait_type": "mood", "value": "a"},
	}}
	m.p().applyFilterAndGroup(api.TypeSchema{})
	m, _ = m.update(key("x"))
	if m.overlay != overlayPicker || m.pickerKind != pickerValues {
		t.Fatalf("mood should open picker, overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "c")
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.last("update").Args["value"] != "c" {
		t.Fatalf("mood %+v", log.last("update").Args)
	}
}

func TestBoardHLMovesCard(t *testing.T) {
	srv, log := newMutServer(t)
	m := loadNamedView(t, namedViewCfg(), "projects")
	m.client = api.NewClient(srv.URL, "t")
	focusMain(&m)
	if m.p().spec.Kind != kindBoard {
		t.Fatal(m.p().spec.Kind)
	}
	obj := m.p().selectedObject()
	if obj == nil {
		t.Fatal("no card")
	}
	next := m.p().board[m.p().boardCol+1]
	m, cmd := m.update(key("L"))
	m = flushMut(t, m, cmd)
	got := log.last("set")
	fj, _ := got.Args["fields-json"].(map[string]any)
	if got.Command != "set" || got.Args["reference"] != obj.ID || fj["status"] != next.Key {
		t.Fatalf("set %+v want status=%q id=%s", got.Args, next.Key, obj.ID)
	}
}

func TestBoardHLUnsetsEmptyColumn(t *testing.T) {
	srv, log := newMutServer(t)
	m := loadNamedView(t, namedViewCfg(), "projects")
	m.client = api.NewClient(srv.URL, "t")
	focusMain(&m)
	empty := -1
	for i, col := range m.p().board {
		if col.Key == "" {
			empty = i
			break
		}
	}
	if empty < 1 {
		t.Fatal("no empty column")
	}
	start := m.p().boardCol
	for i := 0; i < len(m.p().board)+2 && m.p().boardCol < empty; i++ {
		m, cmd := m.update(key("L"))
		if cmd != nil {
			m = flushMut(t, m, cmd)
		}
		if m.p().boardCol == start && i > 0 && cmd == nil {
			t.Fatalf("board col stuck at %d", start)
		}
	}
	if log.count("unset") == 0 {
		t.Fatalf("want unset onto empty column, calls %+v", log.calls)
	}
	fields, _ := log.last("unset").Args["fields"].([]any)
	if len(fields) != 1 || fields[0] != "status" {
		t.Fatalf("unset %+v", log.last("unset").Args)
	}
}

func TestCreateObjectShortcut(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m = submitCreate(t, m, "project", "Nova")
	got := log.last("new")
	if got.Args["type"] != "project" || got.Args["title"] != "Nova" {
		t.Fatalf("new %+v", got.Args)
	}
	if _, ok := got.Args["template"]; ok {
		t.Fatalf("unbound type must omit template: %+v", got.Args)
	}
}

func TestCreatePassesBoundTemplate(t *testing.T) {
	m, log := loadMutBrowse(t)
	m.width, m.height = 80, 24
	focusMain(&m)
	ts := m.schema.Types["project"]
	ts.Templates = []string{"plain", "meeting"}
	ts.DefaultTemplate = "meeting"
	m.schema.Types["project"] = ts
	m, _ = m.openCreateForm("project", nil)
	if m.form.templateID != "meeting" {
		t.Fatalf("form template %q", m.form.templateID)
	}
	out := m.View()
	if !strings.Contains(out, "template meeting") {
		t.Fatalf("form should show bound template:\n%s", out)
	}
	m = fillCreateTitle(t, m, "Nova")
	m, cmd := m.update(key("ctrl+s"))
	m = flushMut(t, m, cmd)
	got := log.last("new")
	if got.Args["template"] != "meeting" {
		t.Fatalf("new %+v", got.Args)
	}
}

func TestCreateOmitsTemplateWhenUnbound(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	ts := m.schema.Types["project"]
	ts.Templates = []string{"plain", "meeting"}
	ts.DefaultTemplate = ""
	m.schema.Types["project"] = ts
	m, _ = m.openCreateForm("project", nil)
	if m.form.templateID != "" {
		t.Fatalf("must not pick among templates: %q", m.form.templateID)
	}
	m = fillCreateTitle(t, m, "Nova")
	m, cmd := m.update(key("ctrl+s"))
	_ = flushMut(t, m, cmd)
	got := log.last("new")
	if _, ok := got.Args["template"]; ok {
		t.Fatalf("unbound type must omit template: %+v", got.Args)
	}
}

func TestDailyEnsureCreatesAndOpens(t *testing.T) {
	m, log := loadMutBrowse(t)
	m.gen = 4
	m, cmd := m.update(dateMsg{
		gen: 4, date: "2026-10-15",
		result: &api.DateResult{Date: "2026-10-15", DailyExists: false},
	})
	m, next := m.update(cmd())
	if log.last("daily").Args["date"] != "2026-10-15" {
		t.Fatalf("daily %+v", log.last("daily"))
	}
	if next == nil {
		t.Fatal("should read created daily note")
	}
	_ = m
}

func TestSaveAdHocRQLQuery(t *testing.T) {
	m, log := loadMutBrowse(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	m.cfgPath = path
	m, _ = m.loadRQL("type:project .status==active")
	if !m.p().sourceIsQuery || m.p().savedQuery != nil {
		t.Fatalf("adhoc query pane %+v", m.p())
	}
	focusMain(&m)
	m, _ = m.update(key("S"))
	for _, r := range "from-rql" {
		m, _ = m.update(runeKey(r))
	}
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got := log.last("query_saved_set")
	if got.Args["name"] != "from-rql" || got.Args["query_string"] != "type:project .status==active" {
		t.Fatalf("save query %+v", got.Args)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "[views.from-rql]") || !strings.Contains(string(body), `query = "from-rql"`) {
		t.Fatalf("config:\n%s", body)
	}
}

func TestDeletePreviewThenConfirm(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, cmd := pressLeader(m, "a")
	if cmd != nil {
		t.Fatal("actions is local")
	}
	pickByID(&m, "delete")
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("preview overlay %v status %s", m.overlay, m.status)
	}
	if !strings.Contains(m.mut.confirmText, "2 backlinks") {
		t.Fatalf("confirm %s", m.mut.confirmText)
	}
	if log.count("delete") != 1 {
		t.Fatalf("preview calls %d", log.count("delete"))
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("delete") != 2 {
		t.Fatalf("apply calls %d", log.count("delete"))
	}
	if log.last("delete").Args["dry-run"] != false {
		t.Fatalf("apply args %+v", log.last("delete").Args)
	}
	if len(m.lastTrash) != 1 {
		t.Fatalf("lastTrash %+v", m.lastTrash)
	}
	if !strings.Contains(m.status, "u restore") && !strings.Contains(m.toastText, "u restore") {
		t.Fatalf("restore offer status=%q toast=%q", m.status, m.toastText)
	}
}

func TestMovePreviewThenConfirm(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = pressLeader(m, "a")
	pickByID(&m, "move")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayPrompt {
		t.Fatalf("dest prompt %v", m.overlay)
	}
	m.mut.promptBuf = "projects/z"
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("preview %v %s", m.overlay, m.status)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("move") != 2 {
		t.Fatalf("move calls %d %+v", log.count("move"), log.calls)
	}
	if log.last("move").Args["dry-run"] != false {
		t.Fatalf("apply %+v", log.last("move").Args)
	}
}

func TestReclassifyPreviewThenForce(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = pressLeader(m, "a")
	pickByID(&m, "reclassify")
	m, _ = m.update(key("enter"))
	pickByID(&m, "person")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("needs_confirm overlay %v %s", m.overlay, m.status)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("reclassify") != 2 {
		t.Fatalf("reclassify %d", log.count("reclassify"))
	}
	if log.last("reclassify").Args["force"] != true {
		t.Fatalf("force %+v", log.last("reclassify").Args)
	}
}

func TestSchemaFlows(t *testing.T) {
	m, log := loadMutBrowse(t)
	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("T"))
	for _, r := range "task" {
		m, _ = m.update(runeKey(r))
	}
	m, _ = m.update(key("enter"))    // name
	m, _ = m.update(key("enter"))    // skip name-field
	m, cmd := m.update(key("enter")) // skip default-path
	m = flushMut(t, m, cmd)
	if log.last("schema_add_type").Args["name"] != "task" {
		t.Fatalf("add type %+v", log.last("schema_add_type").Args)
	}

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("f"))
	for _, r := range "state" {
		m, _ = m.update(runeKey(r))
	}
	m, _ = m.update(key("enter"))
	pickByID(&m, "enum")
	m, _ = m.update(key("enter"))
	for _, r := range "open,done" {
		m, _ = m.update(runeKey(r))
	}
	m, _ = m.update(key("enter"))
	pickByID(&m, "yes")
	m, _ = m.update(key("enter"))
	m, cmd = m.update(key("enter")) // skip default
	m = flushMut(t, m, cmd)
	got := log.last("schema_add_field")
	if got.Args["field_name"] != "state" || got.Args["type"] != "enum" {
		t.Fatalf("add field %+v", got.Args)
	}

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("A"))
	for _, r := range "blocked" {
		m, _ = m.update(runeKey(r))
	}
	m, _ = m.update(key("enter"))
	pickByID(&m, "bool")
	m, _ = m.update(key("enter"))
	m, cmd = m.update(key("enter")) // skip default
	m = flushMut(t, m, cmd)
	if log.last("schema_add_trait").Args["name"] != "blocked" {
		t.Fatalf("add trait %+v", log.last("schema_add_trait").Args)
	}

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("r"))
	pickByID(&m, "project")
	m, _ = m.update(key("enter"))
	for _, r := range "item" {
		m, _ = m.update(runeKey(r))
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("rename preview %v", m.overlay)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.last("schema_rename_type").Args["confirm"] != true {
		t.Fatalf("rename apply %+v", log.last("schema_rename_type").Args)
	}

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("F"))
	pickByID(&m, "status")
	m, _ = m.update(key("enter"))
	for _, r := range "state" {
		m, _ = m.update(runeKey(r))
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("rename field preview %v", m.overlay)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	gotRF := log.last("schema_rename_field")
	if gotRF.Args["old_field"] != "status" || gotRF.Args["new_field"] != "state" || gotRF.Args["confirm"] != true {
		t.Fatalf("rename field %+v", gotRF.Args)
	}
}

func TestSchemaRemoveFlows(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("x"))
	pickByID(&m, "person")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayConfirm {
		t.Fatalf("remove type confirm %v %s", m.overlay, m.status)
	}
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got := log.last("schema_remove_type")
	if got.Args["name"] != "person" || got.Args["force"] != true {
		t.Fatalf("remove type %+v", got.Args)
	}

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("d"))
	pickByID(&m, "due")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayConfirm {
		t.Fatalf("remove field confirm %v %s", m.overlay, m.status)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	gotF := log.last("schema_remove_field")
	if gotF.Args["type_name"] != "project" || gotF.Args["field_name"] != "due" {
		t.Fatalf("remove field %+v", gotF.Args)
	}

	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("t"))
	pickByID(&m, "done")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayConfirm {
		t.Fatalf("remove trait confirm %v %s", m.overlay, m.status)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	gotT := log.last("schema_remove_trait")
	if gotT.Args["name"] != "done" || gotT.Args["force"] != true {
		t.Fatalf("remove trait %+v", gotT.Args)
	}
}

func TestRemoveSavedQuery(t *testing.T) {
	m, log := loadMutBrowse(t)
	m, _ = pressLeader(m, "q")
	if m.overlay != overlayPicker || m.pickerKind != pickerQueries {
		t.Fatalf("queries overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "open")
	m, _ = m.update(key("x"))
	if m.overlay != overlayConfirm {
		t.Fatalf("remove query confirm %v %s", m.overlay, m.status)
	}
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got := log.last("query_saved_remove")
	if got.Args["name"] != "open" {
		t.Fatalf("remove query %+v", got.Args)
	}
}

func TestNoteModeSetField(t *testing.T) {
	m, log := loadMutBrowse(t)
	m.width, m.height = 80, 24
	m, _ = m.update(readMsg{gen: m.gen, result: &api.ReadResult{ObjectID: "projects/a", Path: "projects/a.md", Content: "hi\n"}})
	if m.screen != kindNote {
		t.Fatal("note")
	}
	m, _ = m.update(key("s"))
	if m.overlay != overlayPicker || m.pickerKind != pickerFields {
		t.Fatalf("note set overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "status")
	m, _ = m.update(key("enter"))
	pickByID(&m, "idea")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.last("set").Args["reference"] != "projects/a" {
		t.Fatalf("set %+v", log.last("set").Args)
	}
}

func TestActionsMenuOpens(t *testing.T) {
	m := loadBrowse(t)
	m, _ = pressLeader(m, "a")
	if m.overlay != overlayPicker || m.pickerKind != pickerActions {
		t.Fatalf("overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	if len(m.pickerHit) < 4 {
		t.Fatalf("actions %v", labelsOf(m.pickerHit))
	}
	sawTrash := false
	for _, it := range m.pickerHit {
		if strings.Contains(it.ID, "schema_") {
			t.Fatalf("schema action still in Space a: %s", it.ID)
		}
		if it.ID == "capture" {
			t.Fatal("capture still in Space a")
		}
		if it.ID == "trash" {
			sawTrash = true
		}
	}
	if !sawTrash {
		t.Fatalf("trash missing from Space a: %v", labelsOf(m.pickerHit))
	}
}

func TestCreateDoesNotPrefillBoardColumn(t *testing.T) {
	m := loadNamedView(t, namedViewCfg(), "projects")
	focusMain(&m)
	m, _ = m.openCreateForm("project", nil)
	for _, row := range m.form.rows {
		if row.name == "status" && strings.TrimSpace(row.value) != "" {
			t.Fatalf("board column leaked into create form: %q", row.value)
		}
	}
}

func TestBareSOpensFieldPicker(t *testing.T) {
	m := loadBrowse(t)
	m, _ = m.update(key("s"))
	if m.overlay != overlayPicker || m.pickerKind != pickerFields {
		t.Fatalf("overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
}

func TestSetFieldRefreshesTypeViewDespiteStaleQuery(t *testing.T) {
	srv, log := newMutServer(t)
	m := loadBrowse(t)
	m.client = api.NewClient(srv.URL, "t")
	focusMain(&m)
	obj := m.p().selectedObject()
	if obj == nil || api.ScalarString(obj.Fields["status"]) != "active" {
		t.Fatalf("setup %+v", obj)
	}
	m.queryCache[cacheKey(m.p().sourceQuery, m.p().sourceInputs, nil)] = queryCacheEntry{
		objects:  m.p().objects,
		typeName: "project",
		total:    2,
	}
	m, _ = m.update(key("s"))
	pickByID(&m, "status")
	m, _ = m.update(key("enter"))
	pickByID(&m, "done")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.last("set").Command != "set" {
		t.Fatalf("set not invoked: %+v", log.calls)
	}
	got := m.p().selectedObject()
	if got == nil || got.ID != "projects/a" {
		t.Fatalf("cursor lost: %+v", got)
	}
	if api.ScalarString(got.Fields["status"]) != "done" {
		t.Fatalf("type view still stale: %+v", got.Fields)
	}
	m.p().live = true
	m.p().keepCursor = true
	m.p().restoreID = "projects/a"
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "project",
		objects: []api.Object{{
			ID: "projects/a", Title: "Alpha", Type: "project",
			Fields: map[string]any{"name": "Alpha", "status": "active"},
		}},
	})
	got = m.p().selectedObject()
	if got == nil || got.ID != "projects/a" {
		t.Fatalf("cursor lost after stale query: %+v", got)
	}
	if api.ScalarString(got.Fields["status"]) != "done" {
		t.Fatalf("stale query overwrote mutation: %+v", got.Fields)
	}
}

func TestCreateObjectStaysSelected(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m = submitCreate(t, m, "project", "Nova")
	if log.last("new").Args["title"] != "Nova" {
		t.Fatalf("new %+v", log.last("new").Args)
	}
	sel := m.p().selectedObject()
	if sel == nil || sel.ID != "projects/new" {
		t.Fatalf("created object not focused: %+v ids=%v", sel, idsOf(m.p().filtered))
	}
	if m.created.id != "projects/new" {
		t.Fatalf("toast %+v", m.created)
	}
	if !strings.Contains(m.status, "created") {
		t.Fatalf("status %q", m.status)
	}
}

func TestCreateObjectStaysInViewWhenFilteredOut(t *testing.T) {
	m, _ := loadMutBrowse(t)
	m.width, m.height = 80, 24
	focusMain(&m)
	m = submitCreate(t, m, "project", "Ghost")
	m.p().live = true
	m.p().keepCursor = true
	m.p().restoreID = "projects/new"
	m, cmd := m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "project",
		objects: []api.Object{{
			ID: "projects/a", Title: "Alpha", Type: "project",
			Fields: map[string]any{"name": "Alpha", "status": "active"},
		}},
	})
	if cmd != nil {
		m = execCmds(t, m, cmd)
	}
	if m.screen != kindBrowse {
		t.Fatalf("default after_create is select, screen=%s", m.screen)
	}
	sel := m.p().selectedObject()
	if sel == nil || sel.ID != "projects/new" {
		t.Fatalf("overlay lost: %+v filtered=%v", sel, idsOf(m.p().filtered))
	}
}

func TestCreateRequiredEnumEmptyDoesNotDismiss(t *testing.T) {
	m := loadBrowse(t)
	focusMain(&m)
	ts := m.schema.Types["project"]
	ts.Fields["status"] = api.FieldSchema{Type: "enum", Required: true, Values: []string{"idea", "active"}}
	m.schema.Types["project"] = ts
	m, _ = m.openCreateForm("project", nil)
	m = fillCreateTitle(t, m, "Nova")
	m, _ = m.update(key("ctrl+s"))
	if m.overlay != overlayForm {
		t.Fatalf("empty required enum must keep form, overlay=%v", m.overlay)
	}
	if m.form.err == "" && !strings.Contains(m.status, "required") {
		t.Fatalf("want visible error, status=%q err=%q form=%q", m.status, m.errMsg, m.form.err)
	}
}

func TestMutationAPIErrorShownInFooter(t *testing.T) {
	m, _ := loadMutBrowse(t)
	m.width, m.height = 80, 24
	focusMain(&m)
	m, cmd := m.invokeSet("projects/a", map[string]any{"status": "done"})
	if cmd == nil {
		t.Fatal("invoke should return cmd")
	}
	m, _ = m.update(mutateMsg{kind: mutSet, err: fmt.Errorf("VALIDATION: status is required")})
	if m.errMsg == "" || !strings.Contains(m.errMsg, "VALIDATION") {
		t.Fatalf("errMsg %q", m.errMsg)
	}
	out := m.View()
	if !strings.Contains(out, "VALIDATION") {
		t.Fatalf("footer missing error:\n%s", out)
	}
}

func TestMultiSetConfirmsThenAppliesEach(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	m, _ = m.update(key("s"))
	if m.overlay != overlayPicker || m.pickerKind != pickerFields {
		t.Fatalf("field picker overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "status")
	m, _ = m.update(key("enter"))
	pickByID(&m, "done")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayConfirm {
		t.Fatalf("want confirm, overlay=%v status=%s", m.overlay, m.status)
	}
	if !strings.Contains(m.mut.confirmText, "2 objects") || !strings.Contains(m.mut.confirmText, "status") {
		t.Fatalf("confirm %s", m.mut.confirmText)
	}
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("set") != 1 {
		t.Fatalf("set calls %d %+v", log.count("set"), log.calls)
	}
	got := log.last("set")
	refs, _ := got.Args["references"].([]any)
	if got.Args["confirm"] != true || len(refs) != 2 {
		t.Fatalf("bulk set args %+v", got.Args)
	}
}

func TestMultiDeleteUsesBulk(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	m, _ = pressLeader(m, "a")
	pickByID(&m, "delete")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("preview overlay %v %s", m.overlay, m.status)
	}
	if !strings.Contains(m.mut.confirmText, "2 objects") {
		t.Fatalf("confirm %s", m.mut.confirmText)
	}
	got := log.last("delete")
	refs, _ := got.Args["references"].([]any)
	if log.count("delete") != 1 || len(refs) != 2 || got.Args["confirm"] != false {
		t.Fatalf("preview %+v calls %d", got.Args, log.count("delete"))
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got = log.last("delete")
	if log.count("delete") != 2 || got.Args["confirm"] != true {
		t.Fatalf("apply %+v calls %d", got.Args, log.count("delete"))
	}
	if len(m.lastTrash) != 2 {
		t.Fatalf("lastTrash %+v", m.lastTrash)
	}
}

func TestMultiMoveDirectoryUsesBulk(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	m, _ = pressLeader(m, "a")
	pickByID(&m, "move")
	m, _ = m.update(key("enter"))
	m.mut.promptBuf = "archive/"
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("preview %v %s", m.overlay, m.status)
	}
	got := log.last("move")
	ids, _ := got.Args["object_ids"].([]any)
	if log.count("move") != 1 || len(ids) != 2 || got.Args["destination"] != "archive/" || got.Args["confirm"] != false {
		t.Fatalf("preview %+v calls %d", got.Args, log.count("move"))
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got = log.last("move")
	if log.count("move") != 2 || got.Args["confirm"] != true {
		t.Fatalf("apply %+v calls %d", got.Args, log.count("move"))
	}
}

func TestMultiSetNoCommonFields(t *testing.T) {
	m := loadBrowse(t)
	focusMain(&m)
	p := m.p()
	p.objects = []api.Object{
		{ID: "projects/a", Title: "A", Type: "project", Fields: map[string]any{"name": "A", "status": "active"}},
		{ID: "ghost/1", Title: "G", Type: "ghost"},
	}
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	m, _ = m.update(key("ctrl+a"))
	m, _ = m.update(key("s"))
	if m.status != "no common fields" {
		t.Fatalf("status %q", m.status)
	}
	if m.overlay != overlayNone {
		t.Fatalf("overlay %v", m.overlay)
	}
}

func TestMultiTraitXUsesFirstToggle(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m.p().objects = []api.Object{
		{ID: "n.md:trait:0", Kind: "trait", Type: "done", Fields: map[string]any{"trait_type": "done", "value": "false"}},
		{ID: "n.md:trait:1", Kind: "trait", Type: "done", Fields: map[string]any{"trait_type": "done", "value": "true"}},
	}
	m.p().applyFilterAndGroup(api.TypeSchema{})
	m, _ = m.update(key("ctrl+a"))
	m, _ = m.update(key("x"))
	if m.overlay != overlayConfirm {
		t.Fatalf("confirm overlay=%v %s", m.overlay, m.status)
	}
	if !strings.Contains(m.mut.confirmText, "true") {
		t.Fatalf("target from first item: %s", m.mut.confirmText)
	}
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("update") != 1 {
		t.Fatalf("bulk updates %d %+v", log.count("update"), log.calls)
	}
	got := log.last("update")
	if got.Args["trait"] != "done" || got.Args["value"] != "true" || got.Args["confirm"] != true {
		t.Fatalf("bulk %+v", got.Args)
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
	if !ids["n.md:trait:0"] || !ids["n.md:trait:1"] {
		t.Fatalf("ids %v args %+v", ids, got.Args)
	}
}

func TestMultiBoardHLConfirms(t *testing.T) {
	srv, log := newMutServer(t)
	m := loadNamedView(t, namedViewCfg(), "projects")
	m.client = api.NewClient(srv.URL, "t")
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	m, _ = m.update(key("L"))
	if m.overlay != overlayConfirm {
		t.Fatalf("overlay %v %s", m.overlay, m.status)
	}
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if log.count("set") < 1 {
		t.Fatalf("expected set calls, %+v", log.calls)
	}
}

func TestPartialFailureShowsFailedIDs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/session":
			writeOK(w, map[string]any{"api_version": "1", "vault_path": "/vault", "revision": map[string]any{"generation": "g1", "counter": 1}})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/revision":
			writeOK(w, map[string]any{"generation": "g1", "counter": 1})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/schema":
			writeOK(w, map[string]any{"version": 1, "types": map[string]any{}, "traits": map[string]any{}, "queries": map[string]any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/invoke":
			body, _ := io.ReadAll(r.Body)
			var req invokeCall
			_ = json.Unmarshal(body, &req)
			if req.Command == "set" {
				if refs, ok := req.Args["references"].([]any); ok && len(refs) > 0 {
					items := make([]any, 0, len(refs))
					errors := 0
					for _, v := range refs {
						id, _ := v.(string)
						if id == "projects/b" {
							items = append(items, map[string]any{"id": id, "status": "error", "reason": "nope"})
							errors++
							continue
						}
						items = append(items, map[string]any{"id": id, "status": "modified"})
					}
					writeOK(w, map[string]any{
						"ok": errors == 0, "action": "set", "total": len(refs),
						"modified": len(refs) - errors, "errors": errors, "skipped": 0, "items": items,
					})
					return
				}
				ref, _ := req.Args["reference"].(string)
				if ref == "projects/b" {
					writeErr(w, "FAIL", "nope")
					return
				}
				writeOK(w, map[string]any{"object_id": ref, "file": ref + ".md", "type": "project"})
				return
			}
			handleReadInvoke(w, req)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	m := loadBrowse(t)
	m.client = api.NewClient(srv.URL, "t")
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	m.mut = mutState{
		kind: mutSet, field: "status", targets: []string{"projects/a", "projects/b"},
		fields: map[string]any{"status": "done"}, restoreID: "projects/b",
	}
	m, cmd := m.invokeSetBatch()
	m = flushMut(t, m, cmd)
	if !strings.Contains(m.status, "1/2 applied, 1 failed") && !strings.Contains(m.mut.confirmText, "1/2 applied") {
		t.Fatalf("status=%q confirm=%q", m.status, m.mut.confirmText)
	}
	if !strings.Contains(m.mut.confirmText, "projects/b") {
		t.Fatalf("failed id missing: %s", m.mut.confirmText)
	}
	if m.overlay != overlayConfirm || !m.mut.resultOnly {
		t.Fatalf("result overlay=%v resultOnly=%v", m.overlay, m.mut.resultOnly)
	}
}

func TestCursorRetainedAfterMultiApply(t *testing.T) {
	m, _ := loadMutBrowse(t)
	focusMain(&m)
	m.p().listCur = 1
	m, _ = m.update(key("ctrl+a"))
	if m.p().selectedRowID() != "projects/b" {
		t.Fatalf("cursor %s", m.p().selectedRowID())
	}
	m.mut = mutState{
		kind: mutSet, field: "status", targets: []string{"projects/a", "projects/b"},
		fields: map[string]any{"status": "done"}, restoreID: "projects/b",
	}
	m, cmd := m.invokeSetBatch()
	m, next := m.update(cmd())
	if m.p().restoreID != "projects/b" || !m.p().keepCursor {
		t.Fatalf("restoreID=%s keep=%v", m.p().restoreID, m.p().keepCursor)
	}
	gen := m.p().gen
	m, _ = m.update(queryMsg{
		gen: gen, pane: m.p().id, typeName: "project",
		objects: []api.Object{
			{ID: "projects/a", Title: "Alpha", Type: "project", Fields: map[string]any{"status": "done"}},
			{ID: "projects/b", Title: "Beta", Type: "project", Fields: map[string]any{"status": "done"}},
		},
	})
	if m.p().selectedRowID() != "projects/b" {
		t.Fatalf("cursor after refresh %s", m.p().selectedRowID())
	}
	_ = next
}

func TestCursorNearestNeighbourWhenGone(t *testing.T) {
	m := loadBrowse(t)
	focusMain(&m)
	p := m.p()
	p.listCur = 1
	p.keepCursor = true
	p.restoreID = "projects/b"
	p.objects = []api.Object{
		{ID: "projects/a", Title: "Alpha", Type: "project"},
		{ID: "projects/c", Title: "Gamma", Type: "project"},
	}
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	m.restorePaneCursor(p)
	if p.selectedRowID() != "projects/c" && p.listCur != 1 {
		t.Fatalf("want nearest neighbor, id=%s cur=%d", p.selectedRowID(), p.listCur)
	}
}

func TestMultiSetOverlaysEachRow(t *testing.T) {
	m, _ := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	if m.p().markCount() != 2 {
		t.Fatalf("marks %d", m.p().markCount())
	}
	m.mut = mutState{
		kind: mutSet, field: "status", targets: []string{"projects/a", "projects/b"},
		fields: map[string]any{"status": "done"}, restoreID: "projects/a",
	}
	m, cmd := m.invokeSetBatch()
	m = flushMut(t, m, cmd)
	if m.p().hasMarks() {
		t.Fatal("selection should clear after apply")
	}
	for _, id := range []string{"projects/a", "projects/b"} {
		obj := objectInPane(m.p(), id)
		if obj == nil {
			t.Fatalf("missing %s", id)
		}
		if api.ScalarString(obj.Fields["status"]) != "done" {
			t.Fatalf("%s still stale: %+v", id, obj.Fields)
		}
	}
	if m.p().selectedRowID() != "projects/a" {
		t.Fatalf("cursor %s", m.p().selectedRowID())
	}
}

func TestAddTraitInvokesUpdate(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = pressLeader(m, "a")
	m, _ = m.update(key("a"))
	if m.overlay != overlayPicker || m.pickerKind != pickerTraits {
		t.Fatalf("overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "done")
	m, _ = m.update(key("enter"))
	if m.overlay != overlayPicker || m.pickerKind != pickerValues {
		t.Fatalf("bool picker overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	pickByID(&m, "true")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got := log.last("update")
	if got.Args["ref"] != "projects/a" || got.Args["trait"] != "done" || got.Args["value"] != "true" {
		t.Fatalf("update %+v", got.Args)
	}
	if log.count("update") != 1 {
		t.Fatalf("calls %d", log.count("update"))
	}
}

func TestTraitExistsAndInvalidLineStatus(t *testing.T) {
	m, _ := loadMutBrowse(t)
	focusMain(&m)
	exists := &api.ErrorInfo{
		Code:       "TRAIT_EXISTS",
		Message:    "trait '@due' already exists at notes/a.md:trait:2",
		Suggestion: "Update the existing trait with: rvn update notes/a.md:trait:2 due <value>",
		Details:    json.RawMessage(`{"existing_trait_ids":["notes/a.md:trait:2"]}`),
	}
	m, _ = m.update(mutateMsg{kind: mutTraitAdd, err: exists})
	if !strings.Contains(m.errMsg, "TRAIT_EXISTS") || !strings.Contains(m.errMsg, "notes/a.md:trait:2") {
		t.Fatalf("TRAIT_EXISTS errMsg %q", m.errMsg)
	}

	line := &api.ErrorInfo{
		Code:       "INVALID_LINE",
		Message:    "line 12 is inside a fenced code block",
		Suggestion: "Set traits on body lines outside fenced code blocks",
		Details:    json.RawMessage(`{"reason":"fenced_code","line":12}`),
	}
	m, _ = m.update(mutateMsg{kind: mutTraitAdd, err: line})
	if !strings.Contains(m.errMsg, "INVALID_LINE") || !strings.Contains(m.errMsg, "fenced") {
		t.Fatalf("INVALID_LINE errMsg %q", m.errMsg)
	}
}

func TestRestoreLastTrashUndo(t *testing.T) {
	m, log := loadMutBrowse(t)
	focusMain(&m)
	m, _ = pressLeader(m, "a")
	pickByID(&m, "delete")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if len(m.lastTrash) != 1 {
		t.Fatalf("lastTrash %+v", m.lastTrash)
	}
	ref := m.lastTrash[0]
	m, cmd = m.update(key("u"))
	m = flushMut(t, m, cmd)
	got := log.last("restore")
	if got.Args["reference"] != ref || got.Args["confirm"] != true {
		t.Fatalf("restore %+v", got.Args)
	}
	if len(m.lastTrash) != 0 {
		t.Fatalf("one-shot lastTrash %+v", m.lastTrash)
	}
}

func TestRestoreKeyEmpty(t *testing.T) {
	m := loadBrowse(t)
	m, _ = m.update(key("u"))
	if m.status != "nothing to restore" {
		t.Fatalf("status %q", m.status)
	}
}

func TestTrashViewListsAndRestores(t *testing.T) {
	m, log := loadMutBrowse(t)
	m, _ = pressLeader(m, "a")
	pickByID(&m, "trash")
	m, cmd := m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayPicker || m.pickerKind != pickerTrash {
		t.Fatalf("overlay=%v kind=%v status=%s", m.overlay, m.pickerKind, m.status)
	}
	if log.count("trash_list") != 1 {
		t.Fatalf("trash_list calls %d", log.count("trash_list"))
	}
	pickByID(&m, "projects/a")
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	if m.overlay != overlayConfirm {
		t.Fatalf("preview overlay=%v status=%s", m.overlay, m.status)
	}
	got := log.last("restore")
	if got.Args["reference"] != "projects/a" || got.Args["confirm"] != false {
		t.Fatalf("preview restore %+v", got.Args)
	}
	m, cmd = m.update(key("enter"))
	m = flushMut(t, m, cmd)
	got = log.last("restore")
	if log.count("restore") != 2 || got.Args["confirm"] != true {
		t.Fatalf("apply restore %+v calls %d", got.Args, log.count("restore"))
	}
}
