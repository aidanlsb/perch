package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

const customActionPrefix = "custom:"

func (m Model) paneActions() []config.Action {
	p := m.focusedView()
	if p == nil {
		p = m.p()
	}
	if p == nil || p.viewName == "" || m.cfg == nil {
		return nil
	}
	return m.cfg.Views[p.viewName].Actions
}

func (m Model) actionByKey(key string) (config.Action, bool) {
	for _, a := range m.paneActions() {
		if a.Key == key {
			return a, true
		}
	}
	return config.Action{}, false
}

func actInputs(act config.Action, vals map[string]string) map[string]string {
	if len(act.Inputs) == 0 {
		return vals
	}
	out := make(map[string]string, len(act.Inputs))
	for _, in := range act.Inputs {
		if vals == nil {
			out[in.Name] = ""
			continue
		}
		out[in.Name] = vals[in.Name]
	}
	return out
}

func actionRow(o api.Object) config.Row {
	typ := strings.TrimSpace(o.Type)
	if typ == "" {
		typ = traitTypeOf(o)
	}
	return config.Row{
		ID:     o.ID,
		Path:   o.FilePath,
		Line:   o.Line,
		Type:   typ,
		Value:  traitValueOf(o),
		Fields: o.Fields,
	}
}

func (m Model) runViewAction(act config.Action) (Model, tea.Cmd) {
	if act.IsCreate() {
		return m.runCreateAction(act)
	}
	if act.HasInputs() {
		return m.startActionInputs(act)
	}
	if act.IsOpen() {
		return m.runOpenAction(act)
	}
	if !act.IsInvoke() {
		m.status = "invalid action"
		return m, nil
	}
	return m.runInvokeAction(act)
}

func (m Model) runCreateAction(act config.Action) (Model, tea.Cmd) {
	typ := act.CreateType()
	if typ == "" {
		m.status = "create type required"
		return m, nil
	}
	var row config.Row
	if obj := m.targetObject(); obj != nil {
		row = actionRow(*obj)
	}
	prefills := map[string]string{}
	for k, raw := range act.CreateFields() {
		s, err := config.RenderTemplate(raw, row)
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		prefills[k] = s
	}
	return m.startCreate(typ, prefills, false)
}

func (m Model) runOpenAction(act config.Action) (Model, tea.Cmd) {
	p := m.focusedView()
	if p == nil {
		p = m.p()
	}
	var obj *api.Object
	if p != nil {
		obj = p.selectedObject()
	}
	if obj == nil {
		obj = m.targetObject()
	}
	if obj == nil {
		m.status = "no object"
		return m, nil
	}
	row := actionRow(*obj)
	m.overlay = overlayNone
	if q := act.OpenQuery(); q != "" {
		rendered, err := config.RenderTemplate(q, row)
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		return m.loadRQL(rendered)
	}
	name, err := config.RenderTemplate(act.OpenView(), row)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	return m.loadNamedView(name)
}

func (m Model) runInvokeAction(act config.Action) (Model, tea.Cmd) {
	objs := m.actionObjects()
	if len(objs) == 0 {
		m.status = "no object"
		return m, nil
	}
	ids := make([]string, 0, len(objs))
	byID := make(map[string]api.Object, len(objs))
	for _, o := range objs {
		ids = append(ids, o.ID)
		byID[o.ID] = o
	}
	restore := ids[0]
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	destructive := m.actionDestructive(act)
	dry := destructive && act.SupportsDryRun()
	confirm := act.Confirm || len(ids) > 1 || destructive
	m.mut = mutState{
		kind:      mutCustom,
		action:    act,
		after:     act.AfterMode(),
		targets:   ids,
		restoreID: restore,
		dryRun:    dry,
		ref:       ids[0],
	}
	if dry {
		return m.invokeCustom(byID)
	}
	if confirm {
		label := act.Label
		if label == "" {
			label = act.Invoke
		}
		return m.openConfirm(fmt.Sprintf("%s on %d objects [enter/esc]", label, len(ids)))
	}
	return m.invokeCustom(byID)
}

func (m Model) actionDestructive(act config.Action) bool {
	if act.Destructive() {
		return true
	}
	if inf, ok := m.commandInfo(act.Invoke); ok {
		return inf.Destructive
	}
	return false
}

func (m Model) commandInfo(id string) (api.CommandInfo, bool) {
	id = strings.TrimSpace(id)
	if id == "" || m.commands == nil {
		return api.CommandInfo{}, false
	}
	for _, c := range m.commands.Commands {
		if c.ID == id {
			return c, true
		}
	}
	return api.CommandInfo{}, false
}

func (m Model) invokeCustom(byID map[string]api.Object) (Model, tea.Cmd) {
	ids := m.mutIDs()
	if byID == nil {
		byID = map[string]api.Object{}
		for _, o := range m.actionObjects() {
			byID[o.ID] = o
		}
		for _, id := range ids {
			if _, ok := byID[id]; ok {
				continue
			}
			if o := m.objectByID(id); o != nil {
				byID[id] = *o
			}
		}
	}
	act := m.mut.action
	dry := m.mut.dryRun
	c := m.client
	kind := mutCustom
	m.overlay = overlayNone
	m.loading = true
	n := len(ids)
	if p := m.focusedView(); p != nil && m.mut.restoreID == "" {
		m.mut.restoreID = p.selectedRowID()
	}
	return m, func() tea.Msg {
		defer finishSlow("invoke", time.Now())
		if c == nil {
			return mutateMsg{kind: kind, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), batchBudget(n))
		defer cancel()
		if strings.TrimSpace(act.Invoke) == "update" && api.AllTraitIDs(ids) && len(ids) > 1 {
			return invokeCustomUpdateBulk(ctx, c, kind, act, ids, byID, m.mut.inputVals, dry)
		}
		items := make([]batchItem, 0, n)
		for _, id := range ids {
			if err := ctx.Err(); err != nil {
				items = append(items, batchItem{ID: id, Err: err})
				continue
			}
			obj, ok := byID[id]
			if !ok {
				obj = api.Object{ID: id}
			}
			row := actionRow(obj)
			row.Inputs = actInputs(act, m.mut.inputVals)
			args, err := config.PrepareInvokeArgs(act.Invoke, act.ArgStrings(), row)
			if err != nil {
				items = append(items, batchItem{ID: id, Err: err})
				continue
			}
			if dry && act.SupportsDryRun() {
				args["dry-run"] = true
			}
			itemCtx, itemCancel := context.WithTimeout(ctx, perInvokeTimeout)
			data, err := invokeCustomCommand(itemCtx, c, act.Invoke, args)
			itemCancel()
			items = append(items, batchItem{ID: id, Data: data, Err: err})
		}
		return mutateMsg{kind: kind, batch: items}
	}
}

func invokeCustomUpdateBulk(ctx context.Context, c *api.Client, kind mutKind, act config.Action, ids []string, byID map[string]api.Object, inputs map[string]string, dry bool) mutateMsg {
	obj, ok := byID[ids[0]]
	if !ok {
		obj = api.Object{ID: ids[0]}
	}
	row := actionRow(obj)
	row.Inputs = actInputs(act, inputs)
	args, err := config.PrepareInvokeArgs(act.Invoke, act.ArgStrings(), row)
	if err != nil {
		return mutateMsg{kind: kind, err: err}
	}
	delete(args, "ref")
	delete(args, "trait_id")
	args["trait_ids"] = ids
	args["confirm"] = !dry
	itemCtx, itemCancel := context.WithTimeout(ctx, perInvokeTimeout)
	data, err := invokeCustomCommand(itemCtx, c, act.Invoke, args)
	itemCancel()
	if err != nil {
		return mutateMsg{kind: kind, err: err}
	}
	items := expandCustomUpdateItems(ids[0], args, data)
	return mutateMsg{kind: kind, batch: items}
}

func expandCustomUpdateItems(fallbackID string, args map[string]any, data any) []batchItem {
	res, ok := data.(customResult)
	if !ok {
		return []batchItem{{ID: fallbackID, Data: data}}
	}
	ur, ok := res.Raw.(*api.UpdateTraitResult)
	if !ok || ur == nil || len(ur.Items) == 0 {
		return []batchItem{{ID: fallbackID, Data: data}}
	}
	items := make([]batchItem, 0, len(ur.Items))
	for _, it := range ur.Items {
		id := it.ID
		if id == "" {
			continue
		}
		one := *ur
		one.Items = []api.UpdateTraitItem{it}
		items = append(items, batchItem{ID: id, Data: customResult{Args: args, Raw: &one}})
	}
	if len(items) == 0 {
		return []batchItem{{ID: fallbackID, Data: data}}
	}
	return items
}

type customResult struct {
	Args map[string]any
	Raw  any
}

func invokeCustomCommand(ctx context.Context, c *api.Client, command string, args map[string]any) (any, error) {
	env, err := c.Invoke(ctx, command, args)
	if err != nil {
		return nil, err
	}
	if err := api.InvokeError(env); err != nil {
		return nil, err
	}
	out := customResult{Args: args}
	switch command {
	case "delete":
		var dr api.DeleteResult
		if len(env.Data) > 0 && json.Unmarshal(env.Data, &dr) == nil {
			out.Raw = &dr
			return out, nil
		}
	case "update":
		var ur api.UpdateTraitResult
		if len(env.Data) > 0 && json.Unmarshal(env.Data, &ur) == nil {
			out.Raw = &ur
			return out, nil
		}
	case "set":
		var sr api.SetResult
		if len(env.Data) > 0 && json.Unmarshal(env.Data, &sr) == nil {
			out.Raw = &sr
			return out, nil
		}
	case "unset":
		var ur api.UnsetResult
		if len(env.Data) > 0 && json.Unmarshal(env.Data, &ur) == nil {
			out.Raw = &ur
			return out, nil
		}
	}
	if len(env.Data) > 0 && string(env.Data) != "null" {
		var raw any
		if json.Unmarshal(env.Data, &raw) == nil {
			out.Raw = raw
		}
	}
	return out, nil
}

func (m Model) confirmCustomBatch(items []batchItem) (Model, tea.Cmd) {
	m.mut.dryRun = false
	label := m.mut.action.Label
	if label == "" {
		label = m.mut.action.Invoke
	}
	backlinks := 0
	var fails []string
	for _, it := range items {
		if it.Err != nil {
			fails = append(fails, it.ID+": "+it.Err.Error())
			continue
		}
		res, _ := it.Data.(customResult)
		if dr, ok := res.Raw.(*api.DeleteResult); ok {
			backlinks += dr.BacklinkCount()
		}
	}
	text := fmt.Sprintf("%s on %d objects [enter/esc]", label, len(items))
	if m.mut.action.Invoke == "delete" {
		text = fmt.Sprintf("Move %d objects to trash? (%d backlinks) [enter/esc]", len(items), backlinks)
	}
	if len(fails) > 0 {
		text += "\n" + strings.Join(fails, "\n")
	}
	return m.openConfirm(text)
}

func (m *Model) rememberCustomItem(it batchItem) {
	res, ok := it.Data.(customResult)
	if !ok {
		return
	}
	switch m.mut.action.Invoke {
	case "update":
		if val, ok := res.Args["value"].(string); ok {
			m.mut.promptBuf = val
		}
		m.rememberTraitOverlayFor(it.ID, res.Raw)
	case "set":
		fields, _ := res.Args["fields-json"].(map[string]any)
		m.rememberSetOverlayFor(it.ID, fields, res.Raw)
	case "unset":
		names := m.mut.need
		if raw, ok := res.Args["fields"].([]string); ok {
			names = raw
		}
		m.addOverlay(objectOverlay{id: it.ID, unset: names})
	}
}
