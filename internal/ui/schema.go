package ui

import (
	"context"
	"strings"

	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

type whichItem struct {
	Key   string
	Label string
	Sub   string
	ID    string
}

func (m Model) openSchemaLeader() (Model, tea.Cmd) {
	m.pending = ""
	m.fromNav = false
	m.overlay = overlaySchema
	m.status = "schema"
	return m, nil
}

func (m Model) schemaItems() []whichItem {
	items := []whichItem{
		{Key: "n", Label: "create object", Sub: "type picker", ID: "create"},
	}
	if m.cfg != nil {
		for _, pair := range m.cfg.PinnedCreateKeys() {
			items = append(items, whichItem{
				Key:   pair[0],
				Label: "create " + pair[1],
				Sub:   "pinned",
				ID:    "create:" + pair[1],
			})
		}
	}
	items = append(items,
		whichItem{Key: "a", Label: "add trait", Sub: "cursor object", ID: "trait_add"},
		whichItem{Key: "s", Label: "set field", Sub: "cursor object", ID: "set"},
		whichItem{Key: "T", Label: "new type", Sub: "schema", ID: "schema_add_type"},
		whichItem{Key: "f", Label: "add field", Sub: "schema", ID: "schema_add_field"},
		whichItem{Key: "A", Label: "add trait type", Sub: "schema", ID: "schema_add_trait"},
		whichItem{Key: "r", Label: "rename type", Sub: "schema", ID: "schema_rename_type"},
		whichItem{Key: "F", Label: "rename field", Sub: "schema", ID: "schema_rename_field"},
	)
	return items
}

func (m Model) keysSchema(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc", "q":
		m.overlay = overlayNone
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	return m.dispatchSchemaKey(key)
}

func (m Model) dispatchSchemaKey(key string) (Model, tea.Cmd) {
	if m.cfg != nil {
		if typ, ok := m.cfg.CreateTypeForKey(key); ok {
			return m.startCreate(typ, nil, true)
		}
	}
	var cmd tea.Cmd
	switch key {
	case "n":
		m, cmd = m.startCreate("", nil, true)
	case "a":
		m, cmd = m.startAddTrait()
	case "s":
		m, cmd = m.startSet()
	case "T":
		m, cmd = m.startSchemaAddType()
	case "f":
		m, cmd = m.startSchemaAddField()
	case "A":
		m, cmd = m.startSchemaAddTrait()
	case "r":
		m, cmd = m.startSchemaRenameType()
	case "F":
		m, cmd = m.startSchemaRenameField()
	default:
		return m, nil
	}
	m.mut.fromSchema = true
	return m, cmd
}

func (m Model) startCreate(typeName string, prefills map[string]string, fromSchema bool) (Model, tea.Cmd) {
	m.form = createForm{}
	m.mut = mutState{kind: mutNew, fields: map[string]any{}, fromSchema: fromSchema, step: "type"}
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return m.openCreateTypePicker()
	}
	return m.openCreateForm(typeName, prefills)
}

func (m Model) openCreateTypePicker() (Model, tea.Cmd) {
	m.overlay = overlayPicker
	m.pickerKind = pickerTypes
	m.pickerQ = ""
	m.pickerCur = 0
	m.mut.kind = mutNew
	m.mut.step = "type"
	var items []pickItem
	for _, name := range m.schema.SortedTypeNames() {
		sub := ""
		if m.cfg != nil {
			if pin := m.cfg.PinForType(name); pin != "" {
				sub = pin
			}
		}
		items = append(items, pickItem{Kind: pickerTypes, Label: name, Sub: sub, ID: name, Type: name})
	}
	m.pickerAll = items
	m.refilterPicker()
	m.status = "create type"
	return m, nil
}

func (m Model) startAddTrait() (Model, tea.Cmd) {
	obj := m.targetFileObject()
	if obj == nil {
		m.status = "no object"
		return m, nil
	}
	names := m.schema.SortedTraitNames()
	if len(names) == 0 {
		m.status = "no traits in schema"
		return m, nil
	}
	restore := obj.ID
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	m.mut = mutState{kind: mutTraitAdd, ref: obj.ID, restoreID: restore, step: "trait"}
	return m.openTraitPicker(names)
}

func (m Model) openTraitPicker(names []string) (Model, tea.Cmd) {
	if names == nil {
		names = m.schema.SortedTraitNames()
	}
	m.overlay = overlayPicker
	m.pickerKind = pickerTraits
	m.pickerQ = ""
	m.pickerCur = 0
	m.mut.step = "trait"
	var items []pickItem
	for _, name := range names {
		ts := m.schema.Traits[name]
		sub := ts.Type
		if sub == "" {
			sub = "flag"
		}
		items = append(items, pickItem{Kind: pickerTraits, Label: name, Sub: sub, ID: name})
	}
	m.pickerAll = items
	m.refilterPicker()
	m.status = "trait"
	return m, nil
}

func (m Model) afterTraitPicked(name string) (Model, tea.Cmd) {
	name = strings.TrimSpace(name)
	ts, ok := m.schema.Traits[name]
	if !ok {
		m.status = "unknown trait"
		return m, nil
	}
	m.mut.kind = mutTraitAdd
	m.mut.traitName = name
	m.mut.traitType = name
	m.mut.schema = ts.AsField()
	m.mut.current = strings.TrimSpace(ts.Default)
	m.mut.optional = config.WidgetForType(ts.Type) == config.WidgetNone
	if m.mut.optional || config.WidgetForType(ts.Type) == config.WidgetNone {
		return m.invokeTraitAdd(m.mut.ref, name, "")
	}
	m.mut.step = "value"
	return m.openValueWidget()
}

func (m Model) invokeTraitAdd(ref, trait, value string) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	m.mut.kind = mutTraitAdd
	c := m.client
	return m, runMut(c, mutTraitAdd, func(ctx context.Context) (any, error) {
		return c.TraitAdd(ctx, ref, trait, value)
	})
}
