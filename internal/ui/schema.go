package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

type whichGroup string

const (
	whichNew    whichGroup = "new"
	whichSchema whichGroup = "schema"
)

type whichItem struct {
	Key   string
	Label string
	Sub   string
	ID    string
}

func (m Model) openNewLeader() (Model, tea.Cmd) {
	m.markFromNav()
	m.pending = ""
	m.overlay = overlayWhich
	m.which = whichNew
	m.status = "new"
	return m, nil
}

func (m Model) openSchemaLeader() (Model, tea.Cmd) {
	m.markFromNav()
	m.pending = ""
	m.overlay = overlayWhich
	m.which = whichSchema
	m.status = "schema"
	return m, nil
}

func (m Model) whichItems() []whichItem {
	switch m.which {
	case whichNew:
		return m.newItems()
	case whichSchema:
		return m.schemaItems()
	}
	return nil
}

func (m Model) newItems() []whichItem {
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
	return items
}

func (m Model) schemaItems() []whichItem {
	return []whichItem{
		{Key: "T", Label: "new type", Sub: "schema", ID: "schema_add_type"},
		{Key: "f", Label: "add field", Sub: "schema", ID: "schema_add_field"},
		{Key: "A", Label: "add trait type", Sub: "schema", ID: "schema_add_trait"},
		{Key: "r", Label: "rename type", Sub: "schema", ID: "schema_rename_type"},
		{Key: "F", Label: "rename field", Sub: "schema", ID: "schema_rename_field"},
		{Key: "x", Label: "remove type", Sub: "schema", ID: "schema_remove_type"},
		{Key: "d", Label: "remove field", Sub: "schema", ID: "schema_remove_field"},
		{Key: "t", Label: "remove trait", Sub: "schema", ID: "schema_remove_trait"},
	}
}

func (m Model) keysWhich(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc", "q":
		if m.fromNav {
			m.fromNav = false
			m.which = ""
			return m.openNavPicker()
		}
		m.overlay = overlayNone
		m.which = ""
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	switch m.which {
	case whichNew:
		return m.dispatchNewKey(key)
	case whichSchema:
		return m.dispatchSchemaKey(key)
	}
	return m, nil
}

func (m Model) dispatchNewKey(key string) (Model, tea.Cmd) {
	if m.cfg != nil {
		if typ, ok := m.cfg.CreateTypeForKey(key); ok {
			return m.startCreate(typ, nil, true)
		}
	}
	if key == "n" {
		return m.startCreate("", nil, true)
	}
	return m, nil
}

func (m Model) dispatchSchemaKey(key string) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch key {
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
	case "x":
		m, cmd = m.startSchemaRemoveType()
	case "d":
		m, cmd = m.startSchemaRemoveField()
	case "t":
		m, cmd = m.startSchemaRemoveTrait()
	default:
		return m, nil
	}
	m.mut.fromWhich = whichSchema
	return m, cmd
}

func (m Model) startCreate(typeName string, prefills map[string]string, fromNew bool) (Model, tea.Cmd) {
	m.form = createForm{}
	from := whichGroup("")
	if fromNew {
		from = whichNew
	}
	m.mut = mutState{kind: mutNew, fields: map[string]any{}, fromWhich: from, step: stepType}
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
	m.mut.step = stepType
	var items []pickItem
	for _, name := range m.listedTypeNames() {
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
	objs := m.actionObjects()
	if len(objs) == 0 {
		m.status = "no object"
		return m, nil
	}
	names := m.schema.SortedTraitNames()
	if len(names) == 0 {
		m.status = "no traits in schema"
		return m, nil
	}
	ids := make([]string, 0, len(objs))
	for _, o := range objs {
		ids = append(ids, o.ID)
	}
	restore := ids[0]
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	m.mut = mutState{kind: mutTraitAdd, ref: ids[0], targets: ids, restoreID: restore, step: stepTrait}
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
	m.mut.step = stepTrait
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
	if m.mut.kind == mutSchemaRemoveTrait {
		m.mut.traitName = name
		return m.openConfirm(fmt.Sprintf("Remove trait %s? [enter/esc]", name))
	}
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
		return m.applyTraitAdd("")
	}
	m.mut.step = stepValue
	return m.openValueWidget()
}

func (m Model) applyTraitAdd(value string) (Model, tea.Cmd) {
	m.mut.current = value
	ids := m.mutIDs()
	if len(ids) > 1 {
		name := m.mut.traitName
		if name == "" {
			name = m.mut.traitType
		}
		return m.openConfirm(fmt.Sprintf("set @%s on %d rows [enter/esc]", name, len(ids)))
	}
	ref := m.mut.ref
	if ref == "" && len(ids) == 1 {
		ref = ids[0]
	}
	return m.invokeTraitAdd(ref, m.mut.traitName, value)
}

func (m Model) invokeTraitAdd(ref, trait, value string) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	m.mut.kind = mutTraitAdd
	c := m.client
	return m, runMut(c, mutTraitAdd, func(ctx context.Context) (any, error) {
		return c.UpdateTrait(ctx, ref, trait, value)
	})
}
