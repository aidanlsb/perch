package ui

import (
	"github.com/aidanlsb/perch/internal/api"
)

func (m *Model) rememberSetOverlay(data any) {
	m.rememberSetOverlayFor(m.mut.ref, m.mut.fields, data)
}

func (m *Model) rememberSetOverlayFor(id string, fields map[string]any, data any) {
	if fields == nil {
		fields = m.mut.fields
	}
	unset := false
	if res, ok := data.(*api.SetResult); ok && res != nil {
		if id == "" {
			id = res.ObjectID
		}
		if len(res.UpdatedFields) > 0 {
			fields = res.UpdatedFields
		}
	}
	if res, ok := data.(*api.UnsetResult); ok && res != nil {
		unset = true
		if id == "" {
			id = res.ObjectID
		}
	}
	if unset {
		names := m.mut.need
		if len(names) == 0 && m.mut.field != "" {
			names = []string{m.mut.field}
		}
		m.addOverlay(objectOverlay{id: id, unset: names})
		return
	}
	m.addOverlay(objectOverlay{id: id, fields: copyAnyMap(fields)})
}

func (m *Model) rememberTraitOverlay(data any) {
	if res, ok := data.(*api.UpdateTraitResult); ok && res != nil && len(res.Items) > 1 {
		for _, it := range res.Items {
			id := it.ID
			if id == "" {
				continue
			}
			val := it.NewValue
			if val == "" {
				val = m.mut.current
			}
			m.addOverlay(objectOverlay{id: id, fields: map[string]any{"value": val}})
		}
		return
	}
	m.rememberTraitOverlayFor(m.mut.traitID, data)
}

func (m *Model) rememberTraitOverlayFor(id string, data any) {
	val := m.mut.promptBuf
	if val == "" {
		val = m.mut.current
	}
	if res, ok := data.(*api.UpdateTraitResult); ok && res != nil && len(res.Items) > 0 {
		it := res.Items[0]
		if it.ID != "" {
			id = it.ID
		}
		if it.NewValue != "" {
			val = it.NewValue
		}
	}
	if id == "" {
		return
	}
	m.addOverlay(objectOverlay{id: id, fields: map[string]any{"value": val}})
}

func (m *Model) rememberNewOverlay(res *api.NewObjectResult) {
	id := m.mut.restoreID
	typ := m.mut.objType
	title := m.mut.title
	file := ""
	if res != nil {
		if res.ID != "" {
			id = res.ID
		}
		if res.Type != "" {
			typ = res.Type
		}
		if res.Title != "" {
			title = res.Title
		}
		file = res.File
	}
	if id == "" {
		return
	}
	fields := copyAnyMap(m.mut.fields)
	obj := api.Object{
		ID:       id,
		Type:     typ,
		Title:    title,
		Fields:   fields,
		FilePath: file,
		Kind:     "object",
	}
	m.addOverlay(objectOverlay{id: id, fields: fields, created: &obj})
}

func copyAnyMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
