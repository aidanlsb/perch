package ui

import (
	"context"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	perInvokeTimeout = 15 * time.Second
	maxBatchBudget   = 60 * time.Second
)

func batchBudget(n int) time.Duration {
	d := perInvokeTimeout
	if n > 1 {
		d *= time.Duration(n)
		if d > maxBatchBudget {
			d = maxBatchBudget
		}
	}
	return d
}

func runMut(c *api.Client, kind mutKind, fn func(context.Context) (any, error)) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow(string(kind), time.Now())
		if c == nil {
			return mutateMsg{kind: kind, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), perInvokeTimeout)
		defer cancel()
		data, err := fn(ctx)
		return mutateMsg{kind: kind, data: data, err: err}
	}
}

func (m Model) invokeSet(ref string, fields map[string]any) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	m.mut.kind = mutSet
	m.mut.restoreID = ref
	m.mut.fields = fields
	c := m.client
	return m, runMut(c, mutSet, func(ctx context.Context) (any, error) {
		return c.SetFields(ctx, ref, fields)
	})
}

func (m Model) invokeUnset(ref string, fields []string) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	m.mut.kind = mutSet
	m.mut.restoreID = ref
	m.mut.need = append([]string{}, fields...)
	c := m.client
	return m, runMut(c, mutSet, func(ctx context.Context) (any, error) {
		return c.UnsetFields(ctx, ref, fields)
	})
}

func (m Model) invokeUpdateTrait(ref, trait, value string) (Model, tea.Cmd) {
	if trait == "" {
		trait = m.mut.traitType
	}
	if trait == "" {
		trait = m.mut.traitName
	}
	kind := m.mut.kind
	if kind != mutTrait && kind != mutTraitAdd {
		kind = mutTrait
	}
	m.overlay = overlayNone
	m.loading = true
	m.mut.kind = kind
	m.mut.restoreID = ref
	m.mut.promptBuf = value
	c := m.client
	return m, runMut(c, kind, func(ctx context.Context) (any, error) {
		return c.UpdateTrait(ctx, ref, trait, value)
	})
}

func (m Model) invokeNew(typeName, title string, fields map[string]any) (Model, tea.Cmd) {
	m.loading = true
	m.mut.kind = mutNew
	if m.form.active() {
		m.overlay = overlayForm
	}
	template := ""
	if ts, ok := m.schema.Types[typeName]; ok {
		template = ts.BoundTemplateID()
	}
	c := m.client
	return m, runMut(c, mutNew, func(ctx context.Context) (any, error) {
		return c.CreateObject(ctx, api.NewObjectArgs{
			Type:     typeName,
			Title:    title,
			Template: template,
			Fields:   fields,
		})
	})
}

func (m Model) invokeDelete() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	ref := m.mut.ref
	dry := m.mut.dryRun
	c := m.client
	return m, runMut(c, mutDelete, func(ctx context.Context) (any, error) {
		return c.DeleteObject(ctx, ref, dry)
	})
}

func (m Model) invokeMove() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	src, dest := m.mut.ref, m.mut.dest
	dry, skip := m.mut.dryRun, m.mut.skipTypeCheck
	c := m.client
	return m, runMut(c, mutMove, func(ctx context.Context) (any, error) {
		return c.MoveObject(ctx, src, dest, dry, skip)
	})
}

func (m Model) invokeReclassify() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	ref, nt := m.mut.ref, m.mut.newType
	fields, force := m.mut.fields, m.mut.force
	c := m.client
	return m, runMut(c, mutReclassify, func(ctx context.Context) (any, error) {
		return c.ReclassifyObject(ctx, ref, nt, fields, force)
	})
}

func (m Model) invokeSaveQuery(name, rql string) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	c := m.client
	return m, runMut(c, mutSaveQuery, func(ctx context.Context) (any, error) {
		return c.SaveQuery(ctx, name, rql, nil, "")
	})
}

func (m Model) invokeSchemaAddType() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	name, nf, dp := m.mut.name, m.mut.nameField, m.mut.defaultPath
	m.mut.openType = name
	c := m.client
	return m, runMut(c, mutSchemaAddType, func(ctx context.Context) (any, error) {
		return c.SchemaAddType(ctx, name, nf, dp, "")
	})
}

func (m Model) invokeSchemaAddField() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	in := api.SchemaAddFieldArgs{
		TypeName:  m.mut.typeName,
		FieldName: m.mut.fieldName,
		Type:      m.mut.fieldType,
		Required:  m.mut.fieldReq,
		Default:   m.mut.fieldDef,
		Target:    m.mut.fieldTarget,
		Values:    splitCommaList(m.mut.fieldValues),
	}
	c := m.client
	return m, runMut(c, mutSchemaAddField, func(ctx context.Context) (any, error) {
		return c.SchemaAddField(ctx, in)
	})
}

func (m Model) invokeSchemaAddTrait() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	in := api.SchemaAddTraitArgs{
		Name:    m.mut.traitName,
		Type:    m.mut.fieldType,
		Values:  splitCommaList(m.mut.fieldValues),
		Default: m.mut.fieldDef,
	}
	c := m.client
	return m, runMut(c, mutSchemaAddTrait, func(ctx context.Context) (any, error) {
		return c.SchemaAddTrait(ctx, in)
	})
}

func (m Model) invokeSchemaRenameType(confirm bool) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	oldN, newN := m.mut.oldName, m.mut.newName
	c := m.client
	return m, runMut(c, mutSchemaRenameType, func(ctx context.Context) (any, error) {
		return c.SchemaRenameType(ctx, oldN, newN, confirm)
	})
}

func (m Model) invokeSchemaRenameField(confirm bool) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	tn, oldF, newF := m.mut.typeName, m.mut.field, m.mut.newName
	c := m.client
	return m, runMut(c, mutSchemaRenameField, func(ctx context.Context) (any, error) {
		return c.SchemaRenameField(ctx, tn, oldF, newF, confirm)
	})
}

func (m Model) invokeSchemaRemoveType() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	name := m.mut.name
	c := m.client
	return m, runMut(c, mutSchemaRemoveType, func(ctx context.Context) (any, error) {
		return c.SchemaRemoveType(ctx, name, true)
	})
}

func (m Model) invokeSchemaRemoveField() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	tn, field := m.mut.typeName, m.mut.field
	c := m.client
	return m, runMut(c, mutSchemaRemoveField, func(ctx context.Context) (any, error) {
		return c.SchemaRemoveField(ctx, tn, field)
	})
}

func (m Model) invokeSchemaRemoveTrait() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	name := m.mut.traitName
	c := m.client
	return m, runMut(c, mutSchemaRemoveTrait, func(ctx context.Context) (any, error) {
		return c.SchemaRemoveTrait(ctx, name, true)
	})
}

func (m Model) invokeRemoveQuery() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	name := m.mut.name
	c := m.client
	return m, runMut(c, mutRemoveQuery, func(ctx context.Context) (any, error) {
		return c.RemoveQuery(ctx, name)
	})
}

func fetchEnsureDaily(c *api.Client, gen int, date string) tea.Cmd {
	return func() tea.Msg {
		if c == nil {
			return dailyNoteMsg{gen: gen, date: date, err: errNoClient}
		}
		defer finishSlow("daily", time.Now())
		ctx, cancel := context.WithTimeout(context.Background(), perInvokeTimeout)
		defer cancel()
		res, err := c.EnsureDaily(ctx, date)
		return dailyNoteMsg{gen: gen, date: date, result: res, err: err}
	}
}

func splitCommaList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
