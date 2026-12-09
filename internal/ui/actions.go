package ui

import (
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

var schemaFieldTypes = []string{
	"string", "enum", "ref", "date", "bool", "number", "url", "datetime",
	"string[]", "enum[]", "ref[]",
}

var schemaTraitTypes = []string{
	"string", "enum", "bool", "number", "date", "url", "datetime",
}

func (m Model) openActionsPicker() (Model, tea.Cmd) {
	m.markFromNav()
	m.overlay = overlayPicker
	m.pickerKind = pickerActions
	m.pickerQ = ""
	m.pickerCur = 0
	var items []pickItem
	for _, a := range m.paneActions() {
		sub := a.Key
		switch {
		case a.IsInvoke():
			sub = a.Key + " · " + a.Invoke
		case a.IsCreate():
			sub = a.Key + " · create " + a.CreateType()
		case a.OpenQuery() != "":
			sub = a.Key + " · query"
		case a.OpenView() != "":
			sub = a.Key + " · view"
		}
		items = append(items, pickItem{
			Kind:  pickerActions,
			Label: a.Label,
			ID:    customActionPrefix + a.Key,
			Sub:   sub,
		})
	}
	items = append(items,
		pickItem{Kind: pickerActions, Label: "Add trait to object…", ID: "add_trait", Sub: "a"},
		pickItem{Kind: pickerActions, Label: "Set / edit field…", ID: "set", Sub: "s"},
		pickItem{Kind: pickerActions, Label: "Move / rename object…", ID: "move"},
		pickItem{Kind: pickerActions, Label: "Reclassify object…", ID: "reclassify"},
		pickItem{Kind: pickerActions, Label: "Delete object to trash…", ID: "delete"},
		pickItem{Kind: pickerActions, Label: "Trash…", ID: "trash", Sub: "t"},
	)
	m.pickerAll = items
	m.refilterPicker()
	m.status = "actions"
	return m, nil
}

func (m Model) runAction(id string) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch id {
	case "add_trait":
		m, cmd = m.startAddTrait()
	case "set":
		m, cmd = m.startSet()
	case "move":
		m, cmd = m.startMove()
	case "reclassify":
		m, cmd = m.startReclassify()
	case "delete":
		m, cmd = m.startDelete()
	case "trash":
		m, cmd = m.startTrashView()
	default:
		if strings.HasPrefix(id, customActionPrefix) {
			key := strings.TrimPrefix(id, customActionPrefix)
			if act, ok := m.actionByKey(key); ok {
				return m.runViewAction(act)
			}
		}
		m.overlay = overlayNone
		return m, nil
	}
	m.mut.fromActions = true
	return m, cmd
}

func requiredFieldsWithoutDefault(ts api.TypeSchema, have map[string]any) []string {
	var out []string
	nameField := strings.TrimSpace(ts.NameField)
	for _, name := range ts.FieldNames() {
		if name == nameField {
			continue
		}
		fs := ts.Fields[name]
		if !fs.Required || strings.TrimSpace(fs.Default) != "" {
			continue
		}
		if _, ok := have[name]; ok {
			continue
		}
		out = append(out, name)
	}
	return out
}

func (m Model) startMove() (Model, tea.Cmd) {
	files := m.actionFileObjects()
	if len(files) == 0 {
		m.status = "no object"
		return m, nil
	}
	ids := make([]string, 0, len(files))
	for _, o := range files {
		ids = append(ids, o.ID)
	}
	restore := files[0].ID
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	initial := files[0].ID
	if len(files) > 1 {
		initial = ""
	}
	m.mut = mutState{kind: mutMove, ref: files[0].ID, restoreID: restore, step: stepDest, dryRun: true, targets: ids}
	return m.openPrompt("destination", initial, false)
}

func (m Model) startDelete() (Model, tea.Cmd) {
	files := m.actionFileObjects()
	if len(files) == 0 {
		m.status = "no object"
		return m, nil
	}
	ids := make([]string, 0, len(files))
	for _, o := range files {
		ids = append(ids, o.ID)
	}
	restore := files[0].ID
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	m.mut = mutState{kind: mutDelete, ref: files[0].ID, restoreID: restore, dryRun: true, targets: ids}
	if len(ids) > 1 {
		return m.invokeDeleteBatch()
	}
	return m.invokeDelete()
}

func (m Model) startReclassify() (Model, tea.Cmd) {
	files := m.actionFileObjects()
	if len(files) == 0 {
		m.status = "no object"
		return m, nil
	}
	ids := make([]string, 0, len(files))
	for _, o := range files {
		ids = append(ids, o.ID)
	}
	restore := files[0].ID
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	m.mut = mutState{kind: mutReclassify, ref: files[0].ID, objType: files[0].Type, fields: map[string]any{}, restoreID: restore, step: stepType, targets: ids}
	return m.openMutTypePicker()
}

func (m Model) startReclassifyFields() (Model, tea.Cmd) {
	ts := m.schema.Types[m.mut.newType]
	missing := map[string]struct{}{}
	files := m.actionFileObjects()
	if len(m.mut.targets) > 0 {
		files = nil
		for _, id := range m.mut.targets {
			if o := m.objectByID(id); o != nil {
				if fo := m.fileObjectOf(*o); fo != nil {
					files = append(files, *fo)
				}
			} else {
				files = append(files, api.Object{ID: id, Fields: map[string]any{}})
			}
		}
	}
	if len(files) == 0 {
		if obj := m.targetFileObject(); obj != nil {
			files = []api.Object{*obj}
		}
	}
	for _, obj := range files {
		have := map[string]any{}
		for k, v := range obj.Fields {
			have[k] = v
		}
		for _, name := range requiredFieldsWithoutDefault(ts, have) {
			missing[name] = struct{}{}
		}
	}
	var need []string
	for _, name := range ts.FieldNames() {
		if _, ok := missing[name]; ok {
			need = append(need, name)
		}
	}
	m.mut.need = need
	m.mut.needIdx = 0
	m.mut.fields = map[string]any{}
	return m.nextReclassifyField()
}

func (m Model) nextReclassifyField() (Model, tea.Cmd) {
	if m.mut.needIdx >= len(m.mut.need) {
		m.mut.force = false
		if m.isMulti() {
			return m.invokeReclassifyBatch()
		}
		return m.invokeReclassify()
	}
	name := m.mut.need[m.mut.needIdx]
	ts := m.schema.Types[m.mut.newType]
	m.mut.field = name
	m.mut.schema = ts.Fields[name]
	m.mut.optional = false
	m.mut.current = ""
	m.mut.step = stepValue
	return m.openValueWidget()
}

func (m Model) commitReclassifyField(raw string) (Model, tea.Cmd) {
	val, err := api.CoerceFieldValue(m.mut.schema.Type, raw)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	if m.mut.fields == nil {
		m.mut.fields = map[string]any{}
	}
	m.mut.fields[m.mut.field] = val
	m.mut.needIdx++
	return m.nextReclassifyField()
}

func (m Model) startSchemaAddType() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaAddType, step: stepName}
	return m.openPrompt("type name", "", false)
}

func (m Model) commitSchemaAddTypePrompt(val string) (Model, tea.Cmd) {
	switch m.mut.step {
	case stepName:
		m.mut.name = val
		m.mut.step = stepNameField
		return m.openPrompt("name-field (empty skip)", "", true)
	case stepNameField:
		m.mut.nameField = val
		m.mut.step = stepDefaultPath
		return m.openPrompt("default-path (empty skip)", "", true)
	case stepDefaultPath:
		m.mut.defaultPath = val
		return m.invokeSchemaAddType()
	}
	return m, nil
}

func (m Model) startSchemaAddField() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaAddField, step: stepType}
	if p := m.p(); p != nil && strings.TrimSpace(p.typeName) != "" {
		m.mut.typeName = p.typeName
		m.mut.step = stepFieldName
		return m.openPrompt("field name", "", false)
	}
	return m.openMutTypePicker()
}

func (m Model) commitSchemaAddFieldPrompt(val string) (Model, tea.Cmd) {
	switch m.mut.step {
	case stepFieldName:
		m.mut.fieldName = val
		return m.openChoicePicker("field type", schemaFieldTypes, stepFieldType)
	case stepValues:
		m.mut.fieldValues = val
		return m.afterEnumValues()
	case stepDefault:
		m.mut.fieldDef = val
		return m.invokeSchemaAddField()
	}
	return m, nil
}

func (m Model) afterFieldTypeChosen() (Model, tea.Cmd) {
	base, _ := api.ParseFieldType(m.mut.fieldType)
	switch strings.ToLower(base) {
	case "enum":
		m.mut.step = stepValues
		return m.openPrompt("enum values (comma-separated)", "", false)
	case "ref":
		m.mut.step = stepTarget
		return m.openMutTypePicker()
	default:
		return m.promptRequired()
	}
}

func (m Model) afterEnumValues() (Model, tea.Cmd) {
	if m.mut.kind == mutSchemaAddTrait {
		m.mut.step = stepDefault
		return m.openPrompt("default (empty skip)", "", true)
	}
	return m.promptRequired()
}

func (m Model) promptRequired() (Model, tea.Cmd) {
	return m.openChoicePicker("required", []string{"yes", "no"}, stepRequired)
}

func (m Model) startSchemaAddTrait() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaAddTrait, step: stepName}
	return m.openPrompt("trait name", "", false)
}

func (m Model) commitSchemaAddTraitPrompt(val string) (Model, tea.Cmd) {
	switch m.mut.step {
	case stepName:
		m.mut.traitName = val
		return m.openChoicePicker("trait type", schemaTraitTypes, stepTraitType)
	case stepValues:
		m.mut.fieldValues = val
		m.mut.step = stepDefault
		return m.openPrompt("default (empty skip)", "", true)
	case stepDefault:
		m.mut.fieldDef = val
		return m.invokeSchemaAddTrait()
	}
	return m, nil
}

func (m Model) afterTraitTypeChosen() (Model, tea.Cmd) {
	if strings.EqualFold(m.mut.fieldType, "enum") {
		m.mut.step = stepValues
		return m.openPrompt("enum values (comma-separated)", "", false)
	}
	m.mut.step = stepDefault
	return m.openPrompt("default (empty skip)", "", true)
}

func (m Model) startSchemaRenameType() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaRenameType, step: stepType, dryRun: true}
	return m.openMutTypePicker()
}

func (m Model) startSchemaRenameField() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaRenameField, step: stepType, dryRun: true}
	if p := m.p(); p != nil && strings.TrimSpace(p.typeName) != "" {
		m.mut.typeName = p.typeName
		return m.openRenameFieldPicker(p.typeName)
	}
	return m.openMutTypePicker()
}

func (m Model) openRenameFieldPicker(typeName string) (Model, tea.Cmd) {
	ts := m.schema.Types[typeName]
	obj := api.Object{Type: typeName, Fields: map[string]any{}}
	if cur := m.targetObject(); cur != nil && cur.Type == typeName {
		obj = *cur
	}
	m.mut.step = stepField
	return m.openFieldPicker(obj, ts)
}

func (m Model) startSchemaRemoveType() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaRemoveType, step: stepType}
	return m.openMutTypePicker()
}

func (m Model) startSchemaRemoveField() (Model, tea.Cmd) {
	m.mut = mutState{kind: mutSchemaRemoveField, step: stepType}
	if p := m.p(); p != nil && strings.TrimSpace(p.typeName) != "" {
		m.mut.typeName = p.typeName
		return m.openRenameFieldPicker(p.typeName)
	}
	return m.openMutTypePicker()
}

func (m Model) startSchemaRemoveTrait() (Model, tea.Cmd) {
	names := m.schema.SortedTraitNames()
	if len(names) == 0 {
		m.status = "no traits in schema"
		return m, nil
	}
	m.mut = mutState{kind: mutSchemaRemoveTrait, step: stepTrait}
	return m.openTraitPicker(names)
}
