package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/md"
	tea "github.com/charmbracelet/bubbletea"
)

func TestChromeTickDoesNotMultiply(t *testing.T) {
	m := loadBrowse(t)
	m.loading = true
	m.chromeArmed = false
	mm, cmd := m.Update(chromeTickMsg{})
	m = mm.(Model)
	if !m.chromeArmed {
		t.Fatal("first tick should arm chrome")
	}
	if cmd == nil {
		t.Fatal("first tick should re-arm exactly one Tick")
	}
	mm, cmd = m.Update(key("j"))
	m = mm.(Model)
	if !m.chromeArmed {
		t.Fatal("key while loading must not disarm chrome")
	}
	if cmd != nil {
		msg := cmd()
		if _, ok := msg.(chromeTickMsg); ok {
			t.Fatal("key Update must not start a second chrome Tick")
		}
	}
}

func TestCtrlCQuitsWhileLoading(t *testing.T) {
	m := loadBrowse(t)
	m.loading = true
	m.previewLoading = true
	_, cmd := m.Update(key("ctrl+c"))
	if cmd == nil {
		t.Fatal("ctrl+c")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("got %T", cmd())
	}
}

func TestMapSourceSpanPathologicalInputs(t *testing.T) {
	huge := strings.Repeat("plain line of text without the needle\n", 8000)
	needle := strings.Repeat("zzzz", 4000)
	start := time.Now()
	span := mapSourceSpan(huge, huge, 0, needle)
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("mapSourceSpan too slow: %s", time.Since(start))
	}
	if span.ok() {
		t.Fatalf("missing needle should not highlight: %+v", span)
	}
	span = mapSourceSpan("", "", 0)
	if span.ok() {
		t.Fatalf("empty: %+v", span)
	}
	span = mapSourceSpan("a", "a", -1, "")
	_ = span
}

func TestTinyWidthViewDoesNotHang(t *testing.T) {
	m := loadBrowse(t)
	m.previewOn = true
	m.preview = &api.ReadResult{ObjectID: "projects/a", Path: "projects/a.md", Content: strings.Repeat("word ", 2000)}
	m.previewBody = strings.Repeat("x", 5000)
	m.previewLine = 3
	for _, sz := range [][2]int{{0, 0}, {1, 1}, {-4, 8}, {8, 3}, {40, 12}} {
		m.width, m.height = sz[0], sz[1]
		start := time.Now()
		_ = m.View()
		if time.Since(start) > 500*time.Millisecond {
			t.Fatalf("View %v too slow: %s", sz, time.Since(start))
		}
	}
}

func TestRenderHugeAndNarrow(t *testing.T) {
	big := strings.Repeat("# heading\n\n```\n"+strings.Repeat("aaaa", 2000)+"\n```\n\n", 20)
	start := time.Now()
	out := md.Render(big, 0)
	if time.Since(start) > time.Second {
		t.Fatalf("Render too slow: %s", time.Since(start))
	}
	if out == "" {
		t.Fatal("empty render")
	}
	out = md.Render("hi", -3)
	if out == "" {
		t.Fatal("narrow empty")
	}
}

func TestWatchdogQuitWhileSchemaHangs(t *testing.T) {
	srv := hangingAPI(t, hangAll)
	m := NewModel(Options{Client: api.NewClient(srv.URL, "t"), PollInterval: -1})
	watchdogQuit(t, m, key("q"))
}

func TestWatchdogCtrlCWhileSchemaHangs(t *testing.T) {
	srv := hangingAPI(t, hangAll)
	m := NewModel(Options{Client: api.NewClient(srv.URL, "t"), PollInterval: -1})
	watchdogQuit(t, m, key("ctrl+c"))
}

func TestWatchdogQuitWhilePreviewReadHangs(t *testing.T) {
	srv := hangingAPI(t, hangReads)
	m := readyTodos(t, srv)
	m.previewOn = true
	watchdogQuit(t, m, key("j"), key("q"))
}

func TestWatchdogQuitWhileCustomInvokeHangs(t *testing.T) {
	srv := hangingAPI(t, hangInvoke)
	m := readyTodos(t, srv)
	watchdogQuit(t, m, key("d"), key("q"))
}

func TestWatchdogKeysThenQuitWhilePending(t *testing.T) {
	srv := hangingAPI(t, hangAll)
	m := NewModel(Options{Client: api.NewClient(srv.URL, "t"), PollInterval: -1})
	watchdogQuit(t, m, key("j"), key("k"), key("q"))
}

type hangMode int

const (
	hangAll hangMode = iota
	hangReads
	hangInvoke
)

func hangingAPI(t *testing.T, mode hangMode) *httptest.Server {
	t.Helper()
	stop := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hang := false
		switch mode {
		case hangAll:
			hang = true
		case hangReads:
			if r.URL.Path == "/v1/invoke" {
				hang = peekCommand(r) == "read"
			}
		case hangInvoke:
			if r.URL.Path == "/v1/invoke" {
				cmd := peekCommand(r)
				hang = cmd == "update" || cmd == "set"
			}
		}
		if hang {
			select {
			case <-stop:
				return
			case <-r.Context().Done():
				return
			}
		}
		writeOKEnv(w, r)
	}))
	t.Cleanup(func() {
		close(stop)
		srv.Close()
	})
	return srv
}

func peekCommand(r *http.Request) string {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	var req struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal(body, &req)
	return req.Command
}

func writeOKEnv(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/v1/session":
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{"api_version": "1", "vault_path": "/vault"}})
	case "/v1/revision":
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{"generation": "g", "counter": 1}})
	case "/v1/schema", "/v1/commands", "/v1/health":
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{"version": 1, "types": map[string]any{}, "commands": []any{}}})
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]any{}})
	}
}

func readyTodos(t *testing.T, srv *httptest.Server) Model {
	t.Helper()
	m := NewModel(Options{Config: actionFile(t), Client: api.NewClient(srv.URL, "t"), PollInterval: -1})
	sch := sampleSchema()
	sch.Queries = map[string]api.SavedQuery{"open-todos": {Name: "open-todos", Query: "trait:todo"}}
	m, _ = m.update(schemaMsg{schema: ptrSchema(sch)})
	m, _ = m.loadNamedView("todos")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "todo", queryKind: "trait",
		objects: []api.Object{
			{
				ID: "notes/a.md:trait:0", Kind: "trait", Type: "todo",
				Fields:   map[string]any{"trait_type": "todo", "value": "true", "content": "Ship it"},
				ObjectID: "notes/a", FilePath: "notes/a.md", Line: 3,
			},
		},
	})
	m.width, m.height = 80, 24
	focusMain(&m)
	return m
}

func watchdogQuit(t *testing.T, m Model, keys ...tea.KeyMsg) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pw.Close(); _ = pr.Close() })
	p := tea.NewProgram(m,
		tea.WithInput(pr),
		tea.WithOutput(io.Discard),
		tea.WithoutRenderer(),
		tea.WithContext(ctx),
	)
	done := make(chan error, 1)
	go func() {
		_, err := p.Run()
		done <- err
	}()
	go func() {
		p.Send(tea.WindowSizeMsg{Width: 80, Height: 24})
		for _, k := range keys {
			p.Send(k)
		}
	}()
	start := time.Now()
	select {
	case err := <-done:
		if ctx.Err() != nil {
			t.Fatalf("UI hung until watchdog timeout: %v", err)
		}
		if time.Since(start) > 2*time.Second {
			t.Fatalf("quit too slow: %s", time.Since(start))
		}
	case <-ctx.Done():
		t.Fatal("UI hung: q/ctrl+c did not quit while a request was pending")
	}
}
