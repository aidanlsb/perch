package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/aidanlsb/perch/internal/layout"
)

var dueProject = map[string]api.Projection{"due": {Query: "trait:due at($t)", Select: "value"}}

func TestProjectionSentAndRendered(t *testing.T) {
	var args map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Args map[string]any `json:"args"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		args = req.Args
		writeOK(w, map[string]any{
			"query_kind": "trait", "trait": "todo", "total": 1, "returned": 1,
			"items": []any{map[string]any{
				"id": "a.md:trait:0", "trait_type": "todo", "content": "Ship it", "value": true,
				"file_path": "a.md", "line": 3, "object_id": "a",
				"projected": map[string]any{"due": []any{"2026-12-30"}},
			}},
		})
	}))
	t.Cleanup(srv.Close)

	msg := fetchQuery(api.NewClient(srv.URL, "tok"), "main", 1, "todos", "", 50, 0, api.TypeSchema{}, nil, dueProject)().(queryMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	due, _ := args["project"].(map[string]any)["due"].(map[string]any)
	if due["query"] != "trait:due at($t)" || due["select"] != "value" {
		t.Fatalf("project arg = %#v", args["project"])
	}
	if _, ok := msg.objects[0].Fields["projected"]; ok {
		t.Fatal("projected leaked into Fields")
	}
	cols, _ := listColumns(msg.objects, nil, nil, api.TypeSchema{})
	if want := []string{"content", "trait", "value", "due", "source"}; !slices.Equal(cols, want) {
		t.Fatalf("cols = %v, want %v", cols, want)
	}
	if got := rowCell(msg.objects[0], "due"); got != "2026-12-30" {
		t.Fatalf("due cell = %q", got)
	}
}

func TestProjectionBindsTypeSource(t *testing.T) {
	p := &viewState{sourceBase: "type:project", spec: layout.Spec{
		Kind: kindList, Filter: ".status==active",
		Project: map[string]api.Projection{"open": {Query: "type:issue .project==$row", Select: "title"}},
	}}
	if q, _ := p.resolveWithSelected(""); q != "type:project as $row .status==active" {
		t.Fatalf("query = %q", q)
	}
	p.spec.Project = nil
	if q, _ := p.resolveWithSelected(""); q != "type:project .status==active" {
		t.Fatalf("query without projections = %q", q)
	}
}

func TestProjectionSeparatesCache(t *testing.T) {
	if cacheKey("todos", nil, nil) == cacheKey("todos", nil, dueProject) {
		t.Fatal("views with and without projections share a cache entry")
	}
}

func TestProjectedBoardCardsDoNotMove(t *testing.T) {
	cfg := &config.File{Views: map[string]config.View{"b": {Type: "project", Present: config.Present{
		Kind: kindBoard, GroupBy: "due", Project: dueProject,
	}}}}
	m := loadNamedView(t, cfg, "b")
	focusMain(&m)
	m, cmd := m.moveBoardCard(1)
	if cmd != nil || !strings.Contains(m.status, "projection") {
		t.Fatalf("cmd = %v, status = %q", cmd != nil, m.status)
	}
}
