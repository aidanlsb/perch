package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMutationClientCommands(t *testing.T) {
	var last struct {
		Command string         `json:"command"`
		Args    map[string]any `json:"args"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/invoke" {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		last.Command = ""
		last.Args = nil
		if err := json.Unmarshal(body, &last); err != nil {
			t.Errorf("invoke json: %v", err)
		}
		switch last.Command {
		case "set":
			if refs, ok := last.Args["references"].([]any); ok && len(refs) > 0 {
				confirm, _ := last.Args["confirm"].(bool)
				if !confirm {
					writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
						"preview": true, "action": "set", "total": len(refs),
						"items":   []any{map[string]any{"id": refs[0], "action": "set"}},
						"skipped": []any{}, "fields": map[string]any{"status": "done"},
					}})
					return
				}
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"ok": true, "action": "set", "total": len(refs), "modified": len(refs), "errors": 0, "skipped": 0,
					"items": []any{map[string]any{"id": refs[0], "status": "modified"}},
					"fields": map[string]any{"status": "done"},
				}})
				return
			}
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"file": "p.md", "object_id": "p", "type": "project",
				"updated_fields":  map[string]any{"status": "done"},
				"previous_fields": map[string]any{"status": "active"},
			}})
		case "unset":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"file": "p.md", "object_id": "p", "type": "project",
				"removed_fields": map[string]any{"due": "2026-01-01"},
				"missing_fields": []any{}, "modified": true,
			}})
		case "update":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"action": "update_traits",
				"items": []any{map[string]any{
					"id": "p.md:trait:1", "trait_type": "done",
					"old_value": "false", "new_value": "true", "status": "modified",
				}},
				"total": 1, "modified": 1,
			}})
		case "new":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"id": "projects/n", "file": "projects/n.md", "title": "N", "type": "project",
			}})
		case "daily":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"id": "2026-10-15", "file": "daily/2026-10-15.md", "date": "2026-10-15",
				"created": true, "opened": false,
			}})
		case "add":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"file": "inbox.md", "line": 14, "content": "hello",
			}})
		case "delete":
			if refs, ok := last.Args["references"].([]any); ok && len(refs) > 0 {
				confirm, _ := last.Args["confirm"].(bool)
				if !confirm {
					writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
						"preview": true, "action": "delete", "total": len(refs), "behavior": "trash",
						"items": []any{map[string]any{"id": refs[0], "action": "delete", "details": "⚠ referenced by 2 objects"}},
						"skipped": []any{},
					}})
					return
				}
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"ok": true, "action": "delete", "total": len(refs), "deleted": len(refs), "errors": 0, "skipped": 0,
					"behavior": "trash",
					"items":    []any{map[string]any{"id": refs[0], "status": "deleted"}},
				}})
				return
			}
			dry, _ := last.Args["dry-run"].(bool)
			if dry {
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"preview": true, "object_id": "p", "behavior": "trash",
					"trash_dir": ".trash", "backlinks": []any{"a", "b"},
				}})
				return
			}
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"deleted": "p", "behavior": "trash", "trash_path": ".trash/p.md",
			}})
		case "move":
			if ids, ok := last.Args["object_ids"].([]any); ok && len(ids) > 0 {
				confirm, _ := last.Args["confirm"].(bool)
				dest, _ := last.Args["destination"].(string)
				if !confirm {
					writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
						"preview": true, "action": "move", "total": len(ids), "destination": dest,
						"items":   []any{map[string]any{"id": ids[0], "action": "move"}},
						"skipped": []any{},
					}})
					return
				}
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"ok": true, "action": "move", "total": len(ids), "moved": len(ids), "errors": 0, "skipped": 0,
					"destination": dest,
					"items":       []any{map[string]any{"id": ids[0], "status": "moved"}},
				}})
				return
			}
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"source": "p", "destination": "q",
				"updated_refs": []any{"a"}, "updated_ref_fields": []any{},
			}})
		case "reclassify":
			if refs, ok := last.Args["references"].([]any); ok && len(refs) > 0 {
				confirm, _ := last.Args["confirm"].(bool)
				if !confirm {
					writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
						"preview": true, "action": "reclassify", "new_type": last.Args["new-type"], "total": len(refs),
						"items": []any{map[string]any{
							"id": refs[0], "action": "reclassify", "needs_confirm": true,
							"dropped_fields": []any{"status"},
						}},
						"skipped": []any{},
					}})
					return
				}
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"ok": true, "action": "reclassify", "new_type": last.Args["new-type"],
					"total": len(refs), "reclassified": len(refs), "errors": 0, "skipped": 0,
					"items": []any{map[string]any{"id": refs[0], "status": "reclassified"}},
				}})
				return
			}
			force, _ := last.Args["force"].(bool)
			if !force {
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"object_id": "p", "old_type": "project", "new_type": "note",
					"file": "p.md", "moved": false, "dropped_fields": []any{"status"},
					"needs_confirm": true, "reason": "fields dropped",
				}})
				return
			}
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"object_id": "p", "old_type": "project", "new_type": "note",
				"file": "p.md", "moved": true, "dropped_fields": []any{"status"},
				"needs_confirm": false,
			}})
		case "query_saved_set":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"name": "open", "query": "type:project", "args": []any{}, "status": "created",
			}})
		case "query_saved_remove":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"name": last.Args["name"], "removed": true,
			}})
		case "schema_remove_type":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{"removed": "type", "name": last.Args["name"]}})
		case "schema_remove_trait":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{"removed": "trait", "name": last.Args["name"]}})
		case "schema_remove_field":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"removed": "field", "type": last.Args["type_name"], "field": last.Args["field_name"],
			}})
		case "schema_template_list":
			if tname, _ := last.Args["type"].(string); tname != "" {
				writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
					"type": tname, "templates": []any{"meeting"}, "default_template": "meeting",
				}})
				return
			}
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"templates": []any{map[string]any{"id": "meeting", "file": "templates/meeting.md"}},
			}})
		case "template_list":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"template_dir": "templates",
				"templates":    []any{map[string]any{"path": "meeting.md", "size_bytes": 12}},
			}})
		case "trash_list":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"items": []any{map[string]any{
					"reference": "p", "trash_path": ".trash/p.md",
					"restore_path": "p.md", "kind": "markdown",
				}},
				"total": 1, "trash_dir": ".trash", "deletion_behavior": "trash",
			}})
		case "restore":
			confirm, _ := last.Args["confirm"].(bool)
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"preview": !confirm, "reference": last.Args["reference"],
				"trash_path": ".trash/p.md", "restore_path": "p.md", "kind": "markdown",
				"restored": map[bool]any{true: "p", false: ""}[confirm],
			}})
		case "schema_add_type":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{"name": last.Args["name"]}})
		case "schema_add_field":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{"field": last.Args["field_name"]}})
		case "schema_add_trait":
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{"name": last.Args["name"]}})
		case "schema_rename_type":
			confirm, _ := last.Args["confirm"].(bool)
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"preview": !confirm, "total_changes": 3, "files_to_move": 2,
			}})
		case "schema_rename_field":
			confirm, _ := last.Args["confirm"].(bool)
			writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{
				"preview": !confirm, "total_changes": 4,
			}})
		default:
			writeEnv(w, 200, map[string]any{
				"ok": false, "error": map[string]any{"code": "NO", "message": last.Command},
			})
		}
	}))
	t.Cleanup(srv.Close)

	c := NewClient(srv.URL, "")
	ctx := context.Background()

	set, err := c.SetFields(ctx, "p", map[string]any{"status": "done"})
	if err != nil || set.ObjectID != "p" || set.UpdatedFields["status"] != "done" {
		t.Fatalf("set %v %+v", err, set)
	}
	if last.Command != "set" {
		t.Fatalf("cmd %s", last.Command)
	}
	fj, _ := last.Args["fields-json"].(map[string]any)
	if fj["status"] != "done" || last.Args["reference"] != "p" {
		t.Fatalf("set args %+v", last.Args)
	}

	un, err := c.UnsetFields(ctx, "p", []string{"due"})
	if err != nil || !un.Modified || un.ObjectID != "p" {
		t.Fatalf("unset %v %+v", err, un)
	}
	fields, _ := last.Args["fields"].([]any)
	if last.Command != "unset" || len(fields) != 1 || fields[0] != "due" {
		t.Fatalf("unset args %+v", last.Args)
	}

	up, err := c.UpdateTrait(ctx, "p.md:trait:1", "todo", "true")
	if err != nil || up.Modified != 1 || len(up.Items) != 1 || up.Items[0].NewValue != "true" {
		t.Fatalf("update %v %+v", err, up)
	}
	if last.Command != "update" || last.Args["ref"] != "p.md:trait:1" || last.Args["trait"] != "todo" || last.Args["value"] != "true" {
		t.Fatalf("update args %+v", last.Args)
	}

	bulk, err := c.UpdateTraitBulk(ctx, []string{"p.md:trait:1", "q.md:trait:0"}, "todo", "done", true)
	if err != nil || bulk.Modified != 1 {
		t.Fatalf("bulk %v %+v", err, bulk)
	}
	ids, _ := last.Args["trait_ids"].([]any)
	if last.Command != "update" || last.Args["trait"] != "todo" || last.Args["value"] != "done" || last.Args["confirm"] != true || len(ids) != 2 {
		t.Fatalf("bulk args %+v", last.Args)
	}

	nw, err := c.NewObject(ctx, "project", "N", map[string]any{"status": "idea"})
	if err != nil || nw.ID != "projects/n" || nw.Type != "project" {
		t.Fatalf("new %v %+v", err, nw)
	}
	if last.Command != "new" || last.Args["type"] != "project" || last.Args["title"] != "N" {
		t.Fatalf("new args %+v", last.Args)
	}
	if _, ok := last.Args["template"]; ok {
		t.Fatalf("template must be omitted when unset: %+v", last.Args)
	}

	d, err := c.EnsureDaily(ctx, "2026-10-15")
	if err != nil || d.ID != "2026-10-15" || !d.Created {
		t.Fatalf("daily %v %+v", err, d)
	}
	if last.Command != "daily" || last.Args["date"] != "2026-10-15" {
		t.Fatalf("daily args %+v", last.Args)
	}

	add, err := c.AddCapture(ctx, "hello", "")
	if err != nil || add.Line != 14 {
		t.Fatalf("add %v %+v", err, add)
	}
	if last.Command != "add" || last.Args["text"] != "hello" {
		t.Fatalf("add args %+v", last.Args)
	}
	if _, ok := last.Args["to"]; ok {
		t.Fatalf("empty to should be omitted: %+v", last.Args)
	}
	_, err = c.AddCapture(ctx, "hello", "inbox")
	if err != nil || last.Args["to"] != "inbox" {
		t.Fatalf("add to %v %+v", err, last.Args)
	}

	prev, err := c.DeleteObject(ctx, "p", true)
	if err != nil || !prev.Preview || prev.BacklinkCount() != 2 {
		t.Fatalf("delete preview %v %+v", err, prev)
	}
	del, err := c.DeleteObject(ctx, "p", false)
	if err != nil || del.Deleted != "p" {
		t.Fatalf("delete %v %+v", err, del)
	}
	if last.Args["dry-run"] != false {
		t.Fatalf("delete apply args %+v", last.Args)
	}

	mv, err := c.MoveObject(ctx, "p", "q", false, false)
	if err != nil || mv.Destination != "q" || mv.UpdatedRefCount() != 1 {
		t.Fatalf("move %v %+v", err, mv)
	}
	if last.Args["update-refs"] != true || last.Args["skip-type-check"] != false {
		t.Fatalf("move args %+v", last.Args)
	}

	rc, err := c.ReclassifyObject(ctx, "p", "note", nil, false)
	if err != nil || !rc.NeedsConfirm || len(rc.DroppedFields) != 1 {
		t.Fatalf("reclassify preview %v %+v", err, rc)
	}
	rc, err = c.ReclassifyObject(ctx, "p", "note", map[string]any{"title": "x"}, true)
	if err != nil || rc.NeedsConfirm || !rc.Moved {
		t.Fatalf("reclassify %v %+v", err, rc)
	}

	sq, err := c.SaveQuery(ctx, "open", "type:project", nil, "")
	if err != nil || sq.Status != "created" {
		t.Fatalf("save query %v %+v", err, sq)
	}
	if last.Command != "query_saved_set" || last.Args["query_string"] != "type:project" {
		t.Fatalf("save args %+v", last.Args)
	}
	if _, ok := last.Args["arg"]; ok {
		t.Fatalf("empty arg should be omitted: %+v", last.Args)
	}

	if _, err := c.SchemaAddType(ctx, "task", "title", "tasks", ""); err != nil {
		t.Fatal(err)
	}
	if last.Command != "schema_add_type" || last.Args["name-field"] != "title" || last.Args["default-path"] != "tasks" {
		t.Fatalf("add type args %+v", last.Args)
	}

	if _, err := c.SchemaAddField(ctx, SchemaAddFieldArgs{
		TypeName: "task", FieldName: "state", Type: "enum", Required: true,
		Values: []string{"open", "done"},
	}); err != nil {
		t.Fatal(err)
	}
	if last.Command != "schema_add_field" || last.Args["required"] != true {
		t.Fatalf("add field args %+v", last.Args)
	}
	vals, _ := last.Args["values"].([]any)
	if len(vals) != 2 || vals[0] != "open" {
		t.Fatalf("values %+v", last.Args["values"])
	}

	if _, err := c.SchemaAddTrait(ctx, SchemaAddTraitArgs{Name: "done", Type: "bool"}); err != nil {
		t.Fatal(err)
	}
	if last.Command != "schema_add_trait" || last.Args["type"] != "bool" {
		t.Fatalf("add trait args %+v", last.Args)
	}

	pr, err := c.SchemaRenameType(ctx, "task", "item", false)
	if err != nil || !pr.Preview || pr.TotalChanges != 3 || pr.FilesToMove != 2 {
		t.Fatalf("rename type preview %v %+v", err, pr)
	}
	if last.Args["confirm"] != false || last.Args["rename-default-path"] != true {
		t.Fatalf("rename type args %+v", last.Args)
	}
	ap, err := c.SchemaRenameType(ctx, "task", "item", true)
	if err != nil || ap.Preview {
		t.Fatalf("rename type apply %v %+v", err, ap)
	}

	fp, err := c.SchemaRenameField(ctx, "item", "state", "status", false)
	if err != nil || !fp.Preview || fp.TotalChanges != 4 {
		t.Fatalf("rename field %v %+v", err, fp)
	}

	created, err := c.CreateObject(ctx, NewObjectArgs{Type: "project", Title: "N", Template: "meeting", Fields: map[string]any{"status": "idea"}})
	if err != nil || created.ID != "projects/n" {
		t.Fatalf("create %v %+v", err, created)
	}
	if last.Command != "new" || last.Args["template"] != "meeting" {
		t.Fatalf("new template args %+v", last.Args)
	}

	rm, err := c.RemoveQuery(ctx, "open")
	if err != nil || !rm.Removed || rm.Name != "open" {
		t.Fatalf("remove query %v %+v", err, rm)
	}
	if last.Command != "query_saved_remove" || last.Args["name"] != "open" {
		t.Fatalf("remove query args %+v", last.Args)
	}

	if _, err := c.SchemaRemoveType(ctx, "event", true); err != nil {
		t.Fatal(err)
	}
	if last.Command != "schema_remove_type" || last.Args["name"] != "event" || last.Args["force"] != true {
		t.Fatalf("remove type args %+v", last.Args)
	}
	if _, err := c.SchemaRemoveTrait(ctx, "priority", true); err != nil {
		t.Fatal(err)
	}
	if last.Command != "schema_remove_trait" {
		t.Fatalf("cmd %s", last.Command)
	}
	sf, err := c.SchemaRemoveField(ctx, "person", "nickname")
	if err != nil || sf.Field != "nickname" {
		t.Fatalf("remove field %v %+v", err, sf)
	}

	cat, err := c.SchemaTemplateList(ctx)
	if err != nil || len(cat.Templates) != 1 || cat.Templates[0].ID != "meeting" {
		t.Fatalf("template catalog %v %+v", err, cat)
	}
	bind, err := c.SchemaTypeTemplates(ctx, "item")
	if err != nil || bind.DefaultTemplate != "meeting" || bind.Type != "item" {
		t.Fatalf("type templates %v %+v", err, bind)
	}
	if last.Args["type"] != "item" {
		t.Fatalf("schema_template_list args %+v", last.Args)
	}
	tl, err := c.TemplateList(ctx)
	if err != nil || tl.TemplateDir != "templates" || len(tl.Templates) != 1 {
		t.Fatalf("template_list %v %+v", err, tl)
	}

	tr, err := c.TrashList(ctx, "", "")
	if err != nil || tr.Total != 1 || tr.Items[0].Reference != "p" {
		t.Fatalf("trash list %v %+v", err, tr)
	}
	prevR, err := c.RestoreObject(ctx, "p", false)
	if err != nil || !prevR.Preview {
		t.Fatalf("restore preview %v %+v", err, prevR)
	}
	if last.Args["confirm"] != false {
		t.Fatalf("restore preview args %+v", last.Args)
	}
	apR, err := c.RestoreObject(ctx, "p", true)
	if err != nil || apR.Preview || apR.Restored != "p" {
		t.Fatalf("restore apply %v %+v", err, apR)
	}

	setPrev, err := c.SetFieldsBulk(ctx, []string{"p", "q"}, map[string]any{"status": "done"}, false)
	if err != nil || !setPrev.Preview || setPrev.Total != 2 {
		t.Fatalf("set bulk preview %v %+v", err, setPrev)
	}
	setAp, err := c.SetFieldsBulk(ctx, []string{"p", "q"}, map[string]any{"status": "done"}, true)
	if err != nil || setAp.Preview || setAp.Modified != 2 {
		t.Fatalf("set bulk apply %v %+v", err, setAp)
	}
	refs, _ := last.Args["references"].([]any)
	if last.Command != "set" || last.Args["confirm"] != true || len(refs) != 2 {
		t.Fatalf("set bulk args %+v", last.Args)
	}

	delPrev, err := c.DeleteObjectsBulk(ctx, []string{"p"}, false)
	if err != nil || !delPrev.Preview || delPrev.Behavior != "trash" {
		t.Fatalf("delete bulk preview %v %+v", err, delPrev)
	}
	delAp, err := c.DeleteObjectsBulk(ctx, []string{"p"}, true)
	if err != nil || delAp.Deleted != 1 {
		t.Fatalf("delete bulk apply %v %+v", err, delAp)
	}

	mvPrev, err := c.MoveObjectsBulk(ctx, []string{"p"}, "archive/", false)
	if err != nil || !mvPrev.Preview || mvPrev.Destination != "archive/" {
		t.Fatalf("move bulk preview %v %+v", err, mvPrev)
	}
	objIDs, _ := last.Args["object_ids"].([]any)
	if last.Command != "move" || len(objIDs) != 1 || last.Args["destination"] != "archive/" {
		t.Fatalf("move bulk args %+v", last.Args)
	}
	mvAp, err := c.MoveObjectsBulk(ctx, []string{"p"}, "archive/", true)
	if err != nil || mvAp.Moved != 1 {
		t.Fatalf("move bulk apply %v %+v", err, mvAp)
	}

	rcPrev, err := c.ReclassifyObjectsBulk(ctx, []string{"p"}, "note", nil, false, false)
	if err != nil || !rcPrev.Preview || !rcPrev.Items[0].NeedsConfirm {
		t.Fatalf("reclassify bulk preview %v %+v", err, rcPrev)
	}
	rcAp, err := c.ReclassifyObjectsBulk(ctx, []string{"p"}, "note", map[string]any{"title": "x"}, true, true)
	if err != nil || rcAp.Reclassified != 1 {
		t.Fatalf("reclassify bulk apply %v %+v", err, rcAp)
	}
	if last.Args["force"] != true || last.Args["confirm"] != true {
		t.Fatalf("reclassify bulk args %+v", last.Args)
	}
}

func TestCoerceFieldValue(t *testing.T) {
	s, err := CoerceFieldValue("string", " hello ")
	if err != nil || s != "hello" {
		t.Fatalf("string %v %v", s, err)
	}
	n, err := CoerceFieldValue("number", "12")
	if err != nil || n != int64(12) {
		t.Fatalf("int %v %T %v", n, n, err)
	}
	f, err := CoerceFieldValue("number", "1.5")
	if err != nil || f != 1.5 {
		t.Fatalf("float %v %v", f, err)
	}
	b, err := CoerceFieldValue("bool", "true")
	if err != nil || b != true {
		t.Fatalf("bool %v %v", b, err)
	}
	arr, err := CoerceFieldValue("string[]", "a, b, c")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := arr.([]string)
	if strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("array %v", got)
	}
	nums, err := CoerceFieldValue("number[]", "1, 2")
	if err != nil {
		t.Fatal(err)
	}
	nl, _ := nums.([]any)
	if len(nl) != 2 || nl[0] != int64(1) {
		t.Fatalf("number[] %v", nums)
	}
}

func TestJSONArrayLen(t *testing.T) {
	if JSONArrayLen(nil) != 0 || JSONArrayLen(json.RawMessage("null")) != 0 {
		t.Fatal("empty")
	}
	if JSONArrayLen(json.RawMessage(`["a","b"]`)) != 2 {
		t.Fatal("len")
	}
}
