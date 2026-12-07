package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/aidanlsb/perch/internal/md"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type termSize struct {
	name string
	w, h int
}

var snapshotSizes = []termSize{
	{"80x24", 80, 24},
	{"120x40", 120, 40},
	{"200x60", 200, 60},
}

func TestSnapshotsKeySurfaces(t *testing.T) {
	update := os.Getenv("UPDATE_GOLDEN") == "1"
	dumpDir := os.Getenv("PERCH_DUMP_SNAPSHOTS")
	dir := filepath.Join("testdata", "snapshots")
	if update {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if dumpDir != "" {
		if err := os.MkdirAll(dumpDir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	for _, dark := range []bool{true, false} {
		lipgloss.SetHasDarkBackground(dark)
		md.PinBackground(dark)
		theme := "dark"
		if !dark {
			theme = "light"
		}
		for _, surf := range snapshotSurfaces(t) {
			for _, sz := range snapshotSizes {
				m := surf.model
				m.width, m.height = sz.w, sz.h
				out := m.View()
				plain := ansi.Strip(out)
				assertFits(t, surf.name, sz, plain)

				if dumpDir != "" {
					dumpName := fmt.Sprintf("%s_%s_%s.txt", surf.name, sz.name, theme)
					if err := os.WriteFile(filepath.Join(dumpDir, dumpName), []byte(plain+"\n"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				if sz.name != "80x24" || !dark {
					continue
				}
				name := surf.name + ".txt"
				path := filepath.Join(dir, name)
				if update {
					if err := os.WriteFile(path, []byte(plain+"\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Errorf("%s: missing golden (run UPDATE_GOLDEN=1): %v", name, err)
					continue
				}
				got := plain + "\n"
				if got != string(want) {
					t.Errorf("%s mismatch\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
				}
			}
		}
	}
	lipgloss.SetHasDarkBackground(true)
	md.PinBackground(true)
}

func TestSnapshotASCIIFallback(t *testing.T) {
	m := listSurface(t)
	m.ascii = true
	m.width, m.height = 80, 24
	plain := ansi.Strip(m.View())
	if strings.Contains(plain, "╭") || strings.Contains(plain, "◈") || strings.Contains(plain, "▸") {
		t.Fatalf("ascii mode leaked unicode:\n%s", plain)
	}
	if !strings.Contains(plain, "perch") {
		t.Fatalf("missing brand:\n%s", plain)
	}
	assertFits(t, "ascii", termSize{"80x24", 80, 24}, plain)
}

func TestWideTitleTruncates(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	p := m.p()
	p.objects = []api.Object{{
		ID: "projects/wide", Title: "日本語タイトルと👩‍💻emojiとvery-long-latin-name-that-must-ellipsis",
		Type: "project", Fields: map[string]any{"name": "日本語タイトルと👩‍💻emojiとvery-long-latin-name-that-must-ellipsis", "status": "active"},
	}}
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	plain := ansi.Strip(m.View())
	if strings.Contains(plain, "very-long-latin-name-that-must-ellipsis") {
		t.Fatalf("expected truncation:\n%s", plain)
	}
	if !strings.Contains(plain, "日本語") && !strings.Contains(plain, "…") && !strings.Contains(plain, "...") {
		t.Fatalf("wide title vanished:\n%s", plain)
	}
	assertFits(t, "wide", termSize{"80x24", 80, 24}, plain)
}

func TestListHeaderAlignsWithGutter(t *testing.T) {
	m := loadBrowse(t)
	p := m.p()
	out := ansi.Strip(m.viewList(p, 60, 8, true))
	lines := strings.Split(out, "\n")
	if len(lines) < 2 {
		t.Fatalf("short:\n%s", out)
	}
	head, row := lines[0], lines[1]
	if !strings.Contains(head, "id") {
		t.Fatalf("header:\n%s", head)
	}
	hi := strings.Index(head, "id")
	ri := strings.Index(row, "projects/")
	if hi < 0 || ri < 0 {
		t.Fatalf("missing id/row\n%s", out)
	}
	if lipgloss.Width(head[:hi]) != lipgloss.Width(row[:ri]) {
		t.Fatalf("column misaligned header col %d row col %d\nhead %q\nrow  %q\n%s", lipgloss.Width(head[:hi]), lipgloss.Width(row[:ri]), head, row, out)
	}
}

func TestEmptyStateIsActionable(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	p := m.p()
	p.objects = nil
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	plain := ansi.Strip(m.View())
	if !strings.Contains(plain, "no objects") {
		t.Fatalf("missing empty copy:\n%s", plain)
	}
	if !strings.Contains(plain, "Space n") && !strings.Contains(strings.ToLower(plain), "new") {
		t.Fatalf("empty state should say what to do:\n%s", plain)
	}
}

func TestFooterFitsWidth(t *testing.T) {
	m := loadBrowse(t)
	for _, w := range []int{40, 80, 120} {
		m.width, m.height = w, 24
		foot := footerKeys(m)
		if lipgloss.Width(foot) > w {
			t.Errorf("width %d footer %d: %q", w, lipgloss.Width(foot), foot)
		}
		plain := ansi.Strip(m.viewFooter())
		if lipgloss.Width(plain) > w {
			t.Errorf("styled footer %d > %d: %q", lipgloss.Width(plain), w, plain)
		}
	}
}

func TestHelpIsContextAware(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	m, _ = m.update(key("?"))
	plain := ansi.Strip(m.View())
	if !strings.Contains(plain, "browse") && !strings.Contains(plain, "jk") {
		t.Fatalf("help missing browse keys:\n%s", plain)
	}
	if strings.Contains(plain, "h/l / tab") && strings.Contains(plain, "switch dashboard") {
		t.Fatalf("browse help should not dump home keys:\n%s", plain)
	}
}

func TestToastShowsAndExpires(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	m.flash(toastOK, "applied")
	plain := ansi.Strip(m.View())
	if !strings.Contains(plain, "applied") {
		t.Fatalf("toast missing:\n%s", plain)
	}
	if strings.Contains(plain, "applied") && m.viewFooter() == styleErr.Render("applied") {
		t.Fatal("toast must not steal the footer")
	}
	for m.toastLeft > 0 {
		m, _ = m.update(chromeTickMsg{})
	}
	plain = ansi.Strip(m.View())
	if strings.Contains(plain, "applied") {
		t.Fatalf("toast should auto-dismiss:\n%s", plain)
	}
}

func assertFits(t *testing.T, name string, sz termSize, plain string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(plain, "\n"), "\n")
	if len(lines) > sz.h {
		t.Errorf("%s %s: height %d > %d", name, sz.name, len(lines), sz.h)
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > sz.w {
			t.Errorf("%s %s line %d width %d > %d\n%s", name, sz.name, i+1, w, sz.w, line)
		}
	}
}

type snapSurf struct {
	name  string
	model Model
}

func snapshotSurfaces(t *testing.T) []snapSurf {
	t.Helper()
	return []snapSurf{
		{"home", homeSurface(t)},
		{"nav", navSurface(t)},
		{"list", listSurface(t)},
		{"board", boardSurface(t)},
		{"date", dateSurface(t)},
		{"layout", layoutSurface(t)},
		{"preview", previewSurface(t)},
		{"traitpreview", traitPreviewModel(t, 80, 24)},
		{"note", noteSurface(t)},
		{"backlinks", backlinkSurface(t)},
		{"picker", pickerSurface(t)},
		{"actions", actionsSurface(t)},
		{"new", newSurface(t)},
		{"schema", schemaSurface(t)},
		{"createform", createFormSurface(t)},
		{"help", helpSurface(t)},
		{"confirm", confirmSurface(t)},
		{"datepicker", datepickerSurface(t)},
		{"error", errorSurface(t)},
		{"loading", loadingSurface(t)},
		{"empty", emptySurface(t)},
		{"multiselect", selectSurface(t)},
		{"wide", wideSurface(t)},
	}
}

func listSurface(t *testing.T) Model {
	t.Helper()
	m := loadBrowse(t)
	m.pollInterval = 0
	m.revGeneration = "g1"
	return m
}

func homeSurface(t *testing.T) Model {
	t.Helper()
	m := NewModel(Options{Config: namedViewCfg(), PollInterval: -1})
	m, _ = m.update(schemaMsg{
		schema: ptrSchema(sampleSchema()),
		session: &api.Session{
			VaultPath: "/vaults/aidan", VaultName: "aidan",
			Daily: &api.DailyInfo{TodayID: "2026-10-28", TodayExists: false},
		},
	})
	m, _ = m.goHome()
	m.pollInterval = 0
	return m
}

func navSurface(t *testing.T) Model {
	t.Helper()
	m := homeSurface(t)
	m, _ = pressLeader(m, " ")
	return m
}

func boardSurface(t *testing.T) Model {
	t.Helper()
	m := loadNamedView(t, namedViewCfg(), "projects")
	m.pollInterval = 0
	m.revGeneration = "g1"
	return m
}

func dateSurface(t *testing.T) Model {
	t.Helper()
	m := loadNamedView(t, namedViewCfg(), "week")
	m.pollInterval = 0
	return m
}

func layoutSurface(t *testing.T) Model {
	t.Helper()
	m := NewModel(Options{Config: nestedLayoutCfg(), PollInterval: -1})
	m, _ = m.update(schemaMsg{schema: ptrSchema(sampleSchema())})
	m, _ = m.loadNamedLayout("workspace")
	left := m.viewByID("projects")
	m, _ = m.update(queryMsg{
		gen: left.gen, pane: left.id, typeName: "project",
		objects: []api.Object{
			{ID: "projects/a", Title: "Alpha", Type: "project", Fields: map[string]any{"name": "Alpha", "status": "active"}},
			{ID: "projects/b", Title: "Beta", Type: "project", Fields: map[string]any{"name": "Beta", "status": "idea"}},
		},
	})
	tasks := m.viewByID("tasks")
	m, _ = m.update(queryMsg{
		gen: tasks.gen, pane: tasks.id, typeName: "project",
		objects: []api.Object{
			{ID: "projects/a", Title: "Alpha", Type: "project"},
		},
	})
	notes := m.viewByID("notes")
	m, _ = m.update(queryMsg{
		gen: notes.gen, pane: notes.id, typeName: "person",
		objects: []api.Object{{ID: "people/freya", Title: "Freya", Type: "person"}},
	})
	m.pollInterval = 0
	return m
}

func previewSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m.previewOn = true
	m.setPreview(&api.ReadResult{
		ObjectID: "projects/a",
		Path:     "projects/a.md",
		Content:  "---\nname: Alpha\n---\n\nHello **world**.\n",
	})
	return m
}

func noteSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m = applyNote(t, m, sampleRead())
	return m
}

func backlinkSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	src := &api.ReadResult{
		ObjectID: "people/odin",
		Path:     "people/odin.md",
		Content:  "intro\nsee [[projects/a]] on this line\nmore\n",
	}
	m.readCache["people/odin"] = src
	note := &api.ReadResult{
		ObjectID: "projects/a",
		Path:     "projects/a.md",
		Content:  sampleRead().Content,
		Links:    sampleRead().Links,
		Backlinks: []api.BacklinkGroup{{
			Source:  "people/odin",
			Title:   "Odin",
			Line:    2,
			Snippet: "see [[projects/a]] on this line",
			Lines:   []string{"see [[projects/a]] on this line"},
		}},
	}
	m = applyNote(t, m, note)
	m.pane = paneBacklinks
	m.backIdx = 0
	return m
}

func pickerSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m, _ = pressLeader(m, "t")
	return m
}

func newSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m.cfg = pinCfg(t)
	m = withTodoType(m)
	m, _ = pressLeader(m, "n")
	m.pollInterval = 0
	return m
}

func schemaSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m.cfg = pinCfg(t)
	m = withTodoType(m)
	m, _ = pressLeader(m, "S")
	m.pollInterval = 0
	return m
}

func createFormSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	ts := m.schema.Types["project"]
	st := ts.Fields["status"]
	st.Required = true
	st.Default = "idea"
	ts.Fields["status"] = st
	m.schema.Types["project"] = ts
	m, _ = m.openCreateForm("project", map[string]string{"owner": "people/freya"})
	m.pollInterval = 0
	return m
}

func actionsSurface(t *testing.T) Model {
	t.Helper()
	f, err := config.Parse("config.toml", actionCfg)
	if err != nil {
		t.Fatal(err)
	}
	m := NewModel(Options{Config: f, PollInterval: -1})
	m, _ = m.update(schemaMsg{schema: ptrSchema(sampleSchema())})
	m, _ = m.loadNamedView("todos")
	m, _ = m.update(queryMsg{
		gen: m.p().gen, pane: m.p().id, typeName: "",
		objects: []api.Object{{
			ID: "n.md:trait:0", Kind: "trait", Title: "pay rent", Type: "todo",
			Fields:   map[string]any{"content": "pay rent", "value": "true", "trait_type": "todo"},
			FilePath: "n.md", Line: 3, ObjectID: "n",
		}},
	})
	m, _ = pressLeader(m, "a")
	m.pollInterval = 0
	return m
}

func helpSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m, _ = m.update(key("?"))
	return m
}

func datepickerSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m.daily = &api.DailyInfo{TodayID: "2026-12-06", TodayExists: true}
	m, _ = m.openDatePicker()
	m.pollInterval = 0
	return m
}

func confirmSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m, _ = m.openConfirm("Move projects/a to trash? (2 backlinks)")
	return m
}

func errorSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m.errMsg = "query failed: connection refused"
	m.flash(toastErr, m.errMsg)
	return m
}

func loadingSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	m.loading = true
	p := m.p()
	p.objects = nil
	p.loading = true
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	return m
}

func emptySurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	p := m.p()
	p.objects = nil
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	return m
}

func selectSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	focusMain(&m)
	m, _ = m.update(key("ctrl+a"))
	return m
}

func wideSurface(t *testing.T) Model {
	t.Helper()
	m := listSurface(t)
	p := m.p()
	p.objects = []api.Object{{
		ID: "projects/wide", Title: "日本語タイトル 👩‍💻 and a very long project name that should ellipsis",
		Type: "project",
		Fields: map[string]any{
			"name":   "日本語タイトル 👩‍💻 and a very long project name that should ellipsis",
			"status": "active",
			"due":    "2026-12-01",
		},
	}}
	p.applyFilterAndGroup(m.typeSchemaFor(p))
	return m
}
