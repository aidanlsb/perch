package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/aidanlsb/perch/internal/dateparse"
	tea "github.com/charmbracelet/bubbletea"
)

const inputRefPane = "__action_input_ref__"

func (m Model) startActionInputs(act config.Action) (Model, tea.Cmd) {
	objs := m.actionObjects()
	if act.IsInvoke() && len(objs) == 0 {
		m.status = "no object"
		return m, nil
	}
	ids := make([]string, 0, len(objs))
	for _, o := range objs {
		ids = append(ids, o.ID)
	}
	restore := ""
	if len(ids) > 0 {
		restore = ids[0]
	}
	if p := m.focusedView(); p != nil {
		if cur := p.selectedRowID(); cur != "" {
			restore = cur
		}
	}
	m.mut = mutState{
		kind:      mutCustom,
		action:    act,
		after:     act.AfterMode(),
		targets:   ids,
		restoreID: restore,
		inputVals: map[string]string{},
		inputIdx:  0,
		step:      stepInput,
	}
	if len(ids) > 0 {
		m.mut.ref = ids[0]
	}
	return m.nextActionInput()
}

func (m Model) cursorActionRow() config.Row {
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
		return config.Row{Inputs: m.mut.inputVals}
	}
	row := actionRow(*obj)
	row.Inputs = m.mut.inputVals
	return row
}

func (m Model) nextActionInput() (Model, tea.Cmd) {
	act := m.mut.action
	for m.mut.inputIdx < len(act.Inputs) {
		in := act.Inputs[m.mut.inputIdx]
		res, err := config.ResolveInput(in, m.schema)
		if err != nil {
			m.errMsg = err.Error()
			m.status = err.Error()
			m.clearMut()
			m.overlay = overlayNone
			return m, nil
		}
		if res.Skip {
			m.mut.inputIdx++
			continue
		}
		return m.openActionInput(res)
	}
	return m.finishActionInputs()
}

func (m Model) openActionInput(res config.ResolvedInput) (Model, tea.Cmd) {
	in := res.Input
	m.mut.inputErr = ""
	m.mut.schema = res.Field
	m.mut.optional = !res.Required
	m.mut.step = stepInput
	row := m.cursorActionRow()
	def, err := in.ResolveDefault(row, m.schema)
	if err != nil {
		m.mut.inputErr = err.Error()
		def = ""
	}
	m.mut.current = def
	m.mut.promptLabel = in.PromptLabel()
	m.status = m.mut.promptLabel
	switch res.Widget {
	case config.WidgetDate:
		return m.openActionDate(res, def)
	case config.WidgetChoice:
		m.mut.schema.Values = res.Field.Values
		if len(m.mut.schema.Values) == 0 {
			m.mut.schema.Values = in.Options
		}
		return m.openEnumPicker()
	case config.WidgetBool:
		return m.openBoolPicker()
	case config.WidgetRef:
		return m.openActionRef(res)
	case config.WidgetNumber:
		return m.openPrompt(in.PromptLabel()+" (number)", def, !res.Required)
	default:
		return m.openPrompt(in.PromptLabel(), def, !res.Required)
	}
}

func (m Model) openActionDate(res config.ResolvedInput, def string) (Model, tea.Cmd) {
	today := m.todayTime()
	cur := today
	var mark time.Time
	if s := strings.TrimSpace(def); s != "" {
		if t, err := dateparse.Parse(s, today); err == nil {
			cur = t
			mark = t
		}
	}
	m.datePick = newDatePicker(today, cur, mark, res.Input.PromptLabel(), res.Input.Format)
	m.datePick.optional = !res.Required
	m.dateCur = m.datePick.output()
	m.datePurpose = "input"
	m.overlay = overlayDate
	m.status = res.Input.PromptLabel() + " " + m.dateCur
	return m, nil
}

func (m Model) openActionRef(res config.ResolvedInput) (Model, tea.Cmd) {
	m.overlay = overlayPicker
	m.pickerKind = pickerRefs
	m.pickerQ = ""
	m.pickerCur = 0
	m.mut.step = stepInput
	if res.Input.Kind == config.InputKindRef && res.Input.Query != "" {
		q, ok := m.schema.Queries[res.Input.Query]
		if !ok {
			m.mut.inputErr = "unknown query " + res.Input.Query
			m.status = m.mut.inputErr
			return m.openPrompt(res.Input.PromptLabel(), m.mut.current, !res.Required)
		}
		if q.Name == "" {
			q.Name = res.Input.Query
		}
		m.pickerAll = nil
		m.pickerHit = nil
		m.status = res.Input.PromptLabel()
		gen := m.nextGen()
		return m, fetchQuery(m.client, inputRefPane, gen, q.Query, "", m.queryLimit, 0, api.TypeSchema{}, nil, nil)
	}
	return m.openRefPicker()
}

func (m Model) applyInputRefHits(objects []api.Object) {
	var items []pickItem
	if m.mut.optional {
		items = append(items, pickItem{Kind: pickerRefs, Label: "[skip]", ID: unsetPickID, Unset: true})
	}
	for _, o := range objects {
		title := o.Title
		if title == "" {
			title = o.ID
		}
		items = append(items, pickItem{
			Kind: pickerRefs, Label: title, Sub: o.ID, ID: o.ID, Type: o.Type,
		})
	}
	m.pickerAll = items
	m.refilterPicker()
}

func (m Model) todayTime() time.Time {
	if t, ok := parseDailyID(m.todayID()); ok {
		return t
	}
	return time.Now()
}

func (m Model) commitActionInput(raw string) (Model, tea.Cmd) {
	act := m.mut.action
	if m.mut.inputIdx < 0 || m.mut.inputIdx >= len(act.Inputs) {
		return m.finishActionInputs()
	}
	in := act.Inputs[m.mut.inputIdx]
	now := m.todayTime()
	val, err := config.ValidateEntered(in, raw, m.schema, now)
	if err != nil {
		m.mut.inputErr = err.Error()
		m.status = err.Error()
		return m, nil
	}
	if m.mut.inputVals == nil {
		m.mut.inputVals = map[string]string{}
	}
	m.mut.inputVals[in.Name] = val
	m.mut.inputErr = ""
	m.mut.inputIdx++
	return m.nextActionInput()
}

func (m Model) finishActionInputs() (Model, tea.Cmd) {
	act := m.mut.action
	vals := m.mut.inputVals
	if vals == nil {
		vals = map[string]string{}
	}
	if act.IsOpen() {
		m.mut.action = act
		return m.runOpenActionWithInputs(act, vals)
	}
	return m.continueInvokeAfterInputs(act, vals)
}

func (m Model) runOpenActionWithInputs(act config.Action, vals map[string]string) (Model, tea.Cmd) {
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
		m.clearMut()
		m.overlay = overlayNone
		return m, nil
	}
	row := actionRow(*obj)
	row.Inputs = vals
	m.clearMut()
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

func (m Model) continueInvokeAfterInputs(act config.Action, vals map[string]string) (Model, tea.Cmd) {
	m.mut.inputVals = vals
	m.mut.action = act
	ids := m.mut.targets
	if len(ids) == 0 {
		m.status = "no object"
		m.clearMut()
		m.overlay = overlayNone
		return m, nil
	}
	destructive := m.actionDestructive(act)
	dry := destructive && act.SupportsDryRun()
	confirm := act.Confirm || len(ids) > 1 || destructive
	m.mut.dryRun = dry
	m.mut.kind = mutCustom
	m.mut.after = act.AfterMode()
	if dry {
		return m.invokeCustom(nil)
	}
	if confirm {
		label := act.Label
		if label == "" {
			label = act.Invoke
		}
		return m.openConfirm(fmt.Sprintf("%s on %d objects [enter/esc]", label, len(ids)))
	}
	return m.invokeCustom(nil)
}

func (m Model) collectingActionInput() bool {
	return m.mut.kind == mutCustom && m.mut.action.HasInputs() &&
		m.mut.inputIdx >= 0 && m.mut.inputIdx < len(m.mut.action.Inputs)
}
