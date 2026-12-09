package ui

import (
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/charmbracelet/x/ansi"
)

func fillCreateTitle(t *testing.T, m Model, title string) Model {
	t.Helper()
	if m.overlay != overlayForm {
		t.Fatalf("form overlay %v", m.overlay)
	}
	m.form.cursor = 0
	m, _ = m.update(key("enter"))
	if m.overlay != overlayPrompt {
		t.Fatalf("title prompt %v", m.overlay)
	}
	for _, r := range title {
		m, _ = m.update(runeKey(r))
	}
	m, _ = m.update(key("enter"))
	if m.overlay != overlayForm {
		t.Fatalf("back to form %v err=%s", m.overlay, m.form.err)
	}
	return m
}

func submitCreate(t *testing.T, m Model, typ, title string) Model {
	t.Helper()
	m, cmd := m.startCreate(typ, nil, false)
	if cmd != nil {
		t.Fatalf("unexpected cmd")
	}
	m = fillCreateTitle(t, m, title)
	m, cmd = m.update(key("ctrl+s"))
	return flushMut(t, m, cmd)
}

func pinCfg(t *testing.T) *config.File {
	t.Helper()
	f, err := config.Parse("config.toml", `
after_create = "select"

[create.keys]
t = "todo"
p = "project"

[views.kanban]
type = "project"
kind = "board"
group_by = "status"

[[views.kanban.actions]]
key = "n"
label = "new todo"
create = { type = "todo", fields = { project = "{{id}}" } }
`)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func withTodoType(m Model) Model {
	m.schema.Types["todo"] = api.TypeSchema{
		Name:      "todo",
		NameField: "title",
		Fields: map[string]api.FieldSchema{
			"title":    {Type: "string", Required: true},
			"project":  {Type: "ref", Target: "project"},
			"priority": {Type: "enum", Values: []string{"low", "high"}, Default: "low"},
			"estimate": {Type: "number"},
			"done":     {Type: "bool"},
			"due":      {Type: "date"},
		},
	}
	return m
}

func TestNewLeaderFromBrowseHomeNote(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	m, _ = pressLeader(m, "n")
	if m.overlay != overlayWhich || m.which != whichNew {
		t.Fatalf("browse space n overlay=%v which=%q", m.overlay, m.which)
	}
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "create object") {
		t.Fatalf("new hint missing create object\n%s", out)
	}
	if strings.Contains(out, "add trait") || strings.Contains(out, "new type") {
		t.Fatalf("new leader leaked schema items\n%s", out)
	}

	m = loadBrowse(t)
	m, _ = m.goHome()
	m, _ = pressLeader(m, "n")
	if m.overlay != overlayWhich || m.which != whichNew {
		t.Fatalf("home space n overlay=%v which=%q", m.overlay, m.which)
	}

	m = loadBrowse(t)
	m.width, m.height = 80, 24
	m = applyNote(t, m, sampleRead())
	m, _ = pressLeader(m, "n")
	if m.overlay != overlayWhich || m.which != whichNew {
		t.Fatalf("note space n overlay=%v which=%q", m.overlay, m.which)
	}
}

func TestSchemaLeaderFromBrowseHomeNote(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	m, _ = pressLeader(m, "S")
	if m.overlay != overlayWhich || m.which != whichSchema {
		t.Fatalf("browse space S overlay=%v which=%q", m.overlay, m.which)
	}
	out := ansi.Strip(m.View())
	for _, want := range []string{"new type", "add field", "add trait type", "rename type", "rename field"} {
		if !strings.Contains(out, want) {
			t.Fatalf("schema hint missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "create object") {
		t.Fatalf("schema leader leaked create items\n%s", out)
	}

	m = loadBrowse(t)
	m, _ = m.goHome()
	m, _ = pressLeader(m, "S")
	if m.overlay != overlayWhich || m.which != whichSchema {
		t.Fatalf("home space S overlay=%v which=%q", m.overlay, m.which)
	}

	m = loadBrowse(t)
	m.width, m.height = 80, 24
	m = applyNote(t, m, sampleRead())
	m, _ = pressLeader(m, "S")
	if m.overlay != overlayWhich || m.which != whichSchema {
		t.Fatalf("note space S overlay=%v which=%q", m.overlay, m.which)
	}
}

func TestPinnedCreateKeys(t *testing.T) {
	m := loadNamedView(t, pinCfg(t), "kanban")
	m = withTodoType(m)
	m.width, m.height = 80, 24
	focusMain(&m)
	m, _ = pressLeader(m, "n")
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "create todo") || !strings.Contains(out, "create project") {
		t.Fatalf("pinned labels missing\n%s", out)
	}
	m, _ = m.update(key("t"))
	if m.overlay != overlayForm || m.form.typeName != "todo" {
		t.Fatalf("space n t overlay=%v type=%s", m.overlay, m.form.typeName)
	}

	m = loadNamedView(t, pinCfg(t), "kanban")
	m = withTodoType(m)
	m, _ = pressLeader(m, "n")
	m, _ = m.update(key("n"))
	if m.overlay != overlayPicker || m.pickerKind != pickerTypes {
		t.Fatalf("type picker overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	var todo, project pickItem
	for _, it := range m.pickerHit {
		switch it.ID {
		case "todo":
			todo = it
		case "project":
			project = it
		}
	}
	if todo.Sub != "t" {
		t.Fatalf("todo pin %q", todo.Sub)
	}
	if project.Sub != "p" {
		t.Fatalf("project pin %q", project.Sub)
	}
}

func TestCreateFormNavigationAndDefaults(t *testing.T) {
	m := loadBrowse(t)
	m = withTodoType(m)
	m, _ = m.openCreateForm("todo", nil)
	if m.overlay != overlayForm {
		t.Fatalf("overlay %v", m.overlay)
	}
	if len(m.form.rows) < 2 {
		t.Fatalf("rows %d", len(m.form.rows))
	}
	if !m.form.rows[0].isTitle {
		t.Fatalf("title first %+v", m.form.rows[0])
	}
	pri := -1
	for i, row := range m.form.rows {
		if row.name == "priority" {
			pri = i
			if row.value != "low" {
				t.Fatalf("default %q", row.value)
			}
		}
		if row.required && i > 0 && !m.form.rows[i-1].required && !m.form.rows[i-1].isTitle {
			t.Fatalf("required after optional at %d", i)
		}
	}
	if pri < 0 {
		t.Fatal("priority missing")
	}
	m, _ = m.update(key("j"))
	if m.form.cursor != 1 {
		t.Fatalf("j cursor %d", m.form.cursor)
	}
	m, _ = m.update(key("tab"))
	if m.form.cursor != 2 {
		t.Fatalf("tab cursor %d", m.form.cursor)
	}
	m, _ = m.update(key("shift+tab"))
	if m.form.cursor != 1 {
		t.Fatalf("shift-tab cursor %d", m.form.cursor)
	}
	m, _ = m.update(key("k"))
	if m.form.cursor != 0 {
		t.Fatalf("k cursor %d", m.form.cursor)
	}
}

func TestCreateFormValidation(t *testing.T) {
	m := loadBrowse(t)
	m, _ = m.openCreateForm("project", nil)
	m, _ = m.update(key("ctrl+s"))
	if m.overlay != overlayForm {
		t.Fatalf("empty title overlay %v", m.overlay)
	}
	if !strings.Contains(m.form.err, "required") && !strings.Contains(m.status, "required") {
		t.Fatalf("want required, err=%q status=%q", m.form.err, m.status)
	}
	m = fillCreateTitle(t, m, "Nova")
	m, _ = m.update(key("ctrl+s"))
	if m.form.err != "" && m.overlay == overlayForm && m.loading == false {
		t.Fatalf("optional empty should submit, err=%q", m.form.err)
	}
}

func TestCreateSubmitErrorKeepsForm(t *testing.T) {
	m, _ := loadMutBrowse(t)
	focusMain(&m)
	m, _ = m.openCreateForm("project", nil)
	m = fillCreateTitle(t, m, "Keepme")
	m, _ = m.update(mutateMsg{kind: mutNew, err: errString("object exists")})
	if m.overlay != overlayForm {
		t.Fatalf("overlay %v", m.overlay)
	}
	if !strings.Contains(m.form.err, "object exists") {
		t.Fatalf("err %q", m.form.err)
	}
	if m.form.titleValue() != "Keepme" {
		t.Fatalf("lost title %q", m.form.titleValue())
	}
}

func TestAfterCreateModes(t *testing.T) {
	m, _ := loadMutBrowse(t)
	focusMain(&m)
	m = submitCreate(t, m, "project", "Sel")
	if m.screen != kindBrowse {
		t.Fatalf("select screen %s", m.screen)
	}
	if sel := m.p().selectedObject(); sel == nil || sel.ID != "projects/new" {
		t.Fatalf("select cursor %+v", m.p().selectedObject())
	}

	m, _ = loadMutBrowse(t)
	focusMain(&m)
	m.cfg.AfterCreate = config.AfterCreateOpen
	m, cmd := m.startCreate("project", nil, false)
	_ = cmd
	m = fillCreateTitle(t, m, "Openme")
	m, cmd = m.update(key("ctrl+s"))
	m, next := m.update(cmd())
	if m.histPtr < 0 || m.hist[m.histPtr].Screen != kindNote {
		t.Fatalf("open hist %+v", m.hist)
	}
	if next == nil {
		t.Fatal("open should fetch note")
	}

	m, _ = loadMutBrowse(t)
	focusMain(&m)
	m.cfg.AfterCreate = config.AfterCreateEdit
	m, cmd = m.startCreate("project", nil, false)
	_ = cmd
	m = fillCreateTitle(t, m, "Editme")
	m, cmd = m.update(key("ctrl+s"))
	m, next = m.update(cmd())
	if m.histPtr >= 0 && m.histPtr < len(m.hist) && m.hist[m.histPtr].Screen == kindNote {
		t.Fatal("edit should not open in Perch")
	}
	if next == nil {
		t.Fatal("edit should launch editor")
	}
}

func TestViewCreateActionPrefills(t *testing.T) {
	m := loadNamedView(t, pinCfg(t), "kanban")
	m = withTodoType(m)
	focusMain(&m)
	sel := m.p().selectedObject()
	if sel == nil {
		t.Fatal("no cursor object")
	}
	m, _ = m.update(key("n"))
	if m.overlay != overlayForm || m.form.typeName != "todo" {
		t.Fatalf("overlay=%v type=%s", m.overlay, m.form.typeName)
	}
	var project string
	for _, row := range m.form.rows {
		if row.name == "project" {
			project = row.value
		}
	}
	if project != sel.ID {
		t.Fatalf("prefill project %q want %q", project, sel.ID)
	}
}

func TestNoCreateKeyWithoutAction(t *testing.T) {
	m := loadBrowse(t)
	m, _ = m.update(key("n"))
	if m.overlay != overlayNone || m.form.active() {
		t.Fatalf("bare n overlay=%v form=%q", m.overlay, m.form.typeName)
	}
}

func TestCreateDirtyEscConfirms(t *testing.T) {
	m := loadBrowse(t)
	m, _ = m.openCreateForm("project", nil)
	m = fillCreateTitle(t, m, "Draft")
	m, _ = m.update(key("esc"))
	if m.overlay != overlayConfirm {
		t.Fatalf("dirty esc overlay %v", m.overlay)
	}
	m, _ = m.update(key("esc"))
	if m.overlay != overlayForm {
		t.Fatalf("confirm esc back to form %v", m.overlay)
	}
	m, _ = m.update(key("esc"))
	m, _ = m.update(key("enter"))
	if m.overlay != overlayNone {
		t.Fatalf("discard overlay %v", m.overlay)
	}
}

func TestCreatedToastOpenAndEditKeys(t *testing.T) {
	m, _ := loadMutBrowse(t)
	focusMain(&m)
	m = submitCreate(t, m, "project", "Toast")
	if m.created.id != "projects/new" {
		t.Fatalf("toast %+v", m.created)
	}
	m, cmd := m.update(key("enter"))
	if cmd == nil {
		t.Fatal("enter should open")
	}
	if m.hist[m.histPtr].Screen != kindNote {
		t.Fatalf("enter hist %s", m.hist[m.histPtr].Screen)
	}

	m, _ = loadMutBrowse(t)
	focusMain(&m)
	m.editor = "true"
	m.editorMode = "gui"
	m = submitCreate(t, m, "project", "Toast")
	m, cmd = m.update(key("e"))
	if cmd == nil {
		t.Fatal("e should edit")
	}
	if m.created.id != "" {
		t.Fatal("toast should clear")
	}
}

func TestSchemaLeaderDoesNotSetField(t *testing.T) {
	m := loadBrowse(t)
	m, _ = pressLeader(m, "S")
	m, _ = m.update(key("s"))
	if m.overlay != overlayWhich || m.which != whichSchema {
		t.Fatalf("space S s should stay on schema, overlay=%v which=%q", m.overlay, m.which)
	}
}

func TestActionsAddTraitAndSetField(t *testing.T) {
	m := loadBrowse(t)
	m, _ = pressLeader(m, "a")
	if m.overlay != overlayPicker || m.pickerKind != pickerActions {
		t.Fatalf("overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
	foundTrait, foundSet := false, false
	for _, it := range m.pickerAll {
		if it.ID == "add_trait" {
			foundTrait = true
			if it.Sub != "a" {
				t.Fatalf("add_trait sub %q", it.Sub)
			}
		}
		if it.ID == "set" {
			foundSet = true
			if it.Sub != "s" {
				t.Fatalf("set sub %q", it.Sub)
			}
		}
	}
	if !foundTrait || !foundSet {
		t.Fatalf("actions missing trait/set: %v", labelsOf(m.pickerAll))
	}
	m, _ = m.update(key("s"))
	if m.overlay != overlayPicker || m.pickerKind != pickerFields {
		t.Fatalf("space a s overlay=%v kind=%v", m.overlay, m.pickerKind)
	}

	m = loadBrowse(t)
	if m.schema.Traits == nil {
		m.schema.Traits = map[string]api.TraitSchema{}
	}
	m.schema.Traits["todo"] = api.TraitSchema{Name: "todo", Type: "bool"}
	m, _ = pressLeader(m, "a")
	m, _ = m.update(key("a"))
	if m.overlay != overlayPicker || m.pickerKind != pickerTraits {
		t.Fatalf("space a a overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
}

func TestNewLeaderStaysOpenWithoutPins(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 80, 24
	m, _ = pressLeader(m, "n")
	if m.overlay != overlayWhich || m.which != whichNew {
		t.Fatalf("overlay=%v which=%q", m.overlay, m.which)
	}
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "create object") {
		t.Fatalf("empty pins should still show the new group\n%s", out)
	}
	m, _ = m.update(key("n"))
	if m.overlay != overlayPicker || m.pickerKind != pickerTypes {
		t.Fatalf("space n n overlay=%v kind=%v", m.overlay, m.pickerKind)
	}
}

func TestBuildCreateFormUsesNameFieldOnly(t *testing.T) {
	named := buildCreateForm(api.TypeSchema{
		Name: "item", NameField: "label",
		Fields: map[string]api.FieldSchema{"label": {Type: "string"}, "body": {Type: "string"}},
	}, nil)
	if named.rows[0].name != "label" || named.rows[0].synthetic || !named.rows[0].isTitle {
		t.Fatalf("name_field row %+v", named.rows[0])
	}

	missingField := buildCreateForm(api.TypeSchema{Name: "item", NameField: "label"}, nil)
	if missingField.rows[0].name != "label" || !missingField.rows[0].synthetic || missingField.rows[0].label != "label" {
		t.Fatalf("name_field not in schema %+v", missingField.rows[0])
	}

	noName := buildCreateForm(api.TypeSchema{
		Name:   "item",
		Fields: map[string]api.FieldSchema{"body": {Type: "string"}},
	}, nil)
	if noName.rows[0].name != "" || !noName.rows[0].synthetic || noName.rows[0].label != "name" {
		t.Fatalf("expected explicit name prompt, got %+v", noName.rows[0])
	}
	if noName.rows[0].name == "title" || noName.rows[0].label == "title" {
		t.Fatal("must not synthesize a title field")
	}
}

type errString string

func (e errString) Error() string { return string(e) }
