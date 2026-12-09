package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

type createForm struct {
	typeName   string
	templateID string
	rows       []createRow
	cursor     int
	off        int
	dirty      bool
	err        string
}

type createRow struct {
	name      string
	label     string
	schema    api.FieldSchema
	required  bool
	isTitle   bool
	synthetic bool
	value     string
}

type createdToast struct {
	id   string
	path string
	typ  string
}

func (m Model) openCreateForm(typeName string, prefills map[string]string) (Model, tea.Cmd) {
	typeName = strings.TrimSpace(typeName)
	ts, ok := m.schema.Types[typeName]
	if !ok {
		m.status = "unknown type " + typeName
		m.errMsg = "unknown type " + typeName
		if m.mut.fromWhich == whichNew {
			m.overlay = overlayWhich
			m.which = whichNew
			return m, nil
		}
		m.overlay = overlayNone
		m.clearMut()
		return m, nil
	}
	m.form = buildCreateForm(ts, prefills)
	m.mut.kind = mutNew
	m.mut.objType = typeName
	m.mut.pickedType = true
	m.mut.step = stepForm
	m.mut.fields = map[string]any{}
	return m.showCreateForm()
}

func buildCreateForm(ts api.TypeSchema, prefills map[string]string) createForm {
	if prefills == nil {
		prefills = map[string]string{}
	}
	nameField := strings.TrimSpace(ts.NameField)
	seen := map[string]bool{}
	var rows []createRow
	if nameField != "" {
		fs, ok := ts.Fields[nameField]
		if !ok {
			fs = api.FieldSchema{Type: "string"}
		}
		rows = append(rows, makeCreateRow(nameField, fs, true, true, !ok, prefills))
		seen[nameField] = true
	} else {
		rows = append(rows, createRow{
			label:     "name",
			schema:    api.FieldSchema{Type: "string"},
			required:  true,
			isTitle:   true,
			synthetic: true,
			value:     strings.TrimSpace(prefills[""]),
		})
	}
	var required, optional []createRow
	for _, name := range ts.FieldNames() {
		if seen[name] {
			continue
		}
		fs := ts.Fields[name]
		row := makeCreateRow(name, fs, fs.Required, false, false, prefills)
		if fs.Required {
			required = append(required, row)
		} else {
			optional = append(optional, row)
		}
	}
	rows = append(rows, required...)
	rows = append(rows, optional...)
	dirty := false
	for _, row := range rows {
		if strings.TrimSpace(prefills[row.name]) != "" {
			dirty = true
			break
		}
	}
	return createForm{typeName: ts.Name, templateID: ts.BoundTemplateID(), rows: rows, dirty: dirty}
}

func makeCreateRow(name string, fs api.FieldSchema, required, isTitle, synthetic bool, prefills map[string]string) createRow {
	val := strings.TrimSpace(prefills[name])
	if val == "" {
		val = strings.TrimSpace(fs.Default)
	}
	label := name
	if isTitle && synthetic && label == "" {
		label = "name"
	}
	return createRow{
		name:      name,
		label:     label,
		schema:    fs,
		required:  required,
		isTitle:   isTitle,
		synthetic: synthetic,
		value:     val,
	}
}

func (f createForm) titleValue() string {
	for _, r := range f.rows {
		if r.isTitle {
			return strings.TrimSpace(r.value)
		}
	}
	return ""
}

func (f createForm) active() bool {
	return strings.TrimSpace(f.typeName) != ""
}

func (m Model) showCreateForm() (Model, tea.Cmd) {
	m.overlay = overlayForm
	m.mut.kind = mutNew
	m.mut.step = stepForm
	m.datePurpose = ""
	m.status = "create " + m.form.typeName
	return m, nil
}

func (m Model) keysForm(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "ctrl+c":
		return m, tea.Quit
	case "ctrl+s":
		return m.submitCreateForm()
	case "esc":
		return m.cancelCreateForm()
	case "enter":
		return m.editCreateRow()
	case "tab", "j", "down":
		m.moveCreateRow(1)
		return m, nil
	case "shift+tab", "k", "up":
		m.moveCreateRow(-1)
		return m, nil
	}
	return m, nil
}

func (m *Model) moveCreateRow(delta int) {
	n := len(m.form.rows)
	if n == 0 {
		return
	}
	m.form.cursor = (m.form.cursor + delta + n) % n
}

func (m Model) cancelCreateForm() (Model, tea.Cmd) {
	if m.form.dirty {
		m.mut.kind = mutNew
		m.mut.step = stepCancel
		return m.openConfirm("discard create form? [enter/esc]")
	}
	return m.abortCreateForm()
}

func (m Model) abortCreateForm() (Model, tea.Cmd) {
	fromWhich := m.mut.fromWhich
	m.form = createForm{}
	m.clearMut()
	m.overlay = overlayNone
	if fromWhich == whichNew {
		return m.openNewLeader()
	}
	return m, nil
}

func (m Model) editCreateRow() (Model, tea.Cmd) {
	if m.form.cursor < 0 || m.form.cursor >= len(m.form.rows) {
		return m, nil
	}
	row := m.form.rows[m.form.cursor]
	m.mut.kind = mutNew
	m.mut.step = stepEdit
	m.mut.field = row.name
	m.mut.schema = row.schema
	m.mut.current = row.value
	m.mut.optional = !row.required
	m.mut.objType = m.form.typeName
	return m.openValueWidget()
}

func (m Model) commitFormField(raw string) (Model, tea.Cmd) {
	if !m.form.active() || m.form.cursor < 0 || m.form.cursor >= len(m.form.rows) {
		return m.showCreateForm()
	}
	row := m.form.rows[m.form.cursor]
	val, err := m.validateCreateValue(row, raw)
	if err != nil {
		m.form.err = err.Error()
		m.mut.inputErr = err.Error()
		m.status = err.Error()
		return m, nil
	}
	if m.form.rows[m.form.cursor].value != val {
		m.form.dirty = true
	}
	m.form.rows[m.form.cursor].value = val
	m.form.err = ""
	m.mut.inputErr = ""
	return m.showCreateForm()
}

func (m Model) validateCreateValue(row createRow, raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		if row.required {
			return "", fmt.Errorf("%s is required", row.label)
		}
		return "", nil
	}
	in := config.ActionInput{Name: row.name, Prompt: row.label}
	if row.synthetic {
		in.Kind = config.InputKindText
	} else {
		in.Schema = "field:" + m.form.typeName + "." + row.name
	}
	return config.ValidateEntered(in, s, m.schema, m.todayTime())
}

func (m Model) submitCreateForm() (Model, tea.Cmd) {
	if !m.form.active() {
		return m, nil
	}
	fields := map[string]any{}
	for i, row := range m.form.rows {
		val, err := m.validateCreateValue(row, row.value)
		if err != nil {
			m.form.cursor = i
			m.form.err = err.Error()
			m.status = err.Error()
			return m.showCreateForm()
		}
		m.form.rows[i].value = val
		if row.synthetic || row.isTitle || strings.TrimSpace(val) == "" {
			continue
		}
		coerced, err := api.CoerceFieldValue(row.schema.Type, val)
		if err != nil {
			m.form.cursor = i
			m.form.err = err.Error()
			m.status = err.Error()
			return m.showCreateForm()
		}
		fields[row.name] = coerced
	}
	title := m.form.titleValue()
	if title == "" {
		label := "name"
		for i, row := range m.form.rows {
			if row.isTitle {
				m.form.cursor = i
				if strings.TrimSpace(row.label) != "" {
					label = row.label
				}
				break
			}
		}
		m.form.err = label + " is required"
		m.status = m.form.err
		return m.showCreateForm()
	}
	m.mut.objType = m.form.typeName
	m.mut.title = title
	m.mut.fields = fields
	m.form.err = ""
	return m.invokeNew(m.form.typeName, title, fields)
}

func (m Model) creatingForm() bool {
	return m.mut.kind == mutNew && m.form.active()
}

func (m Model) afterCreateMode() string {
	global := AfterCreateSelectSafe(m.cfg)
	if p := m.focusedView(); p != nil && p.viewName != "" && m.cfg != nil {
		if v, ok := m.cfg.Views[p.viewName]; ok {
			return v.AfterCreateMode(global)
		}
	}
	return global
}

func AfterCreateSelectSafe(f *config.File) string {
	if f == nil {
		return config.AfterCreateSelect
	}
	return f.AfterCreateMode()
}
