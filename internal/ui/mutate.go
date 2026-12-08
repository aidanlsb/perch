package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

type mutKind string

const (
	mutNone              mutKind = ""
	mutSet               mutKind = "set"
	mutTrait             mutKind = "trait"
	mutNew               mutKind = "new"
	mutCapture           mutKind = "capture"
	mutMove              mutKind = "move"
	mutReclassify        mutKind = "reclassify"
	mutDelete            mutKind = "delete"
	mutSchemaAddType     mutKind = "schema_add_type"
	mutSchemaAddField    mutKind = "schema_add_field"
	mutSchemaAddTrait    mutKind = "schema_add_trait"
	mutSchemaRenameType  mutKind = "schema_rename_type"
	mutSchemaRenameField mutKind = "schema_rename_field"
	mutSaveQuery         mutKind = "save_query"
	mutCustom            mutKind = "custom"
	mutTraitAdd          mutKind = "trait_add"
)

const unsetPickID = "__unset__"

type mutState struct {
	kind          mutKind
	step          string
	ref           string
	objType       string
	traitID       string
	traitType     string
	field         string
	schema        api.FieldSchema
	current       string
	optional      bool
	allowEmpty    bool
	title         string
	fields        map[string]any
	need          []string
	needIdx       int
	dest          string
	newType       string
	force         bool
	dryRun        bool
	skipTypeCheck bool
	confirmText   string
	promptLabel   string
	promptBuf     string
	captureTo     string
	name          string
	nameField     string
	defaultPath   string
	fieldName     string
	fieldType     string
	fieldValues   string
	fieldTarget   string
	fieldReq      bool
	fieldDef      string
	traitName     string
	oldName       string
	newName       string
	typeName      string
	restoreID     string
	openType      string
	viewName      string
	view          config.View
	fromActions   bool
	fromWhich     whichGroup
	pickedType    bool
	targets       []string
	resultOnly    bool
	unsetOp       bool
	dests         map[string]string
	boardOps      []boardOp
	action        config.Action
	after         string
	inputVals     map[string]string
	inputIdx      int
	inputErr      string
}

type mutateMsg struct {
	kind  mutKind
	err   error
	data  any
	batch []batchItem
}

type dailyNoteMsg struct {
	gen    int
	date   string
	result *api.DailyNoteResult
	err    error
}

func (m *Model) clearMut() {
	m.mut = mutState{}
	if m.datePurpose == "value" || m.datePurpose == "input" || m.datePurpose == "form" {
		m.datePurpose = ""
		m.datePick = datePicker{}
	}
}

func (m Model) keysPrompt(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc":
		return m.promptEscape()
	case "enter":
		return m.commitPrompt()
	case "backspace":
		m.mut.promptBuf = dropLastRune(m.mut.promptBuf)
		return m, nil
	case "ctrl+d":
		if m.mut.optional && m.collectingActionInput() {
			return m.commitActionInput("")
		}
		if m.mut.optional && m.mut.kind == mutSet && m.mut.step == "value" {
			return m.applyUnset()
		}
	case "ctrl+s":
		if m.creatingForm() {
			m, cmd := m.commitFormField(m.mut.promptBuf)
			if cmd != nil {
				return m, cmd
			}
			if m.form.err != "" {
				return m, nil
			}
			return m.submitCreateForm()
		}
	case "ctrl+c":
		return m, tea.Quit
	}
	if text := typedText(msg); text != "" {
		m.mut.promptBuf += text
		m.mut.inputErr = ""
	}
	return m, nil
}

func (m Model) keysConfirm(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc", "q":
		return m.confirmEscape()
	case "enter":
		return m.applyConfirmed()
	case "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) openPrompt(label, initial string, allowEmpty bool) (Model, tea.Cmd) {
	m.overlay = overlayPrompt
	m.mut.promptLabel = label
	m.mut.promptBuf = initial
	m.mut.allowEmpty = allowEmpty
	m.status = label
	return m, nil
}

func (m Model) openConfirm(text string) (Model, tea.Cmd) {
	m.overlay = overlayConfirm
	m.mut.confirmText = text
	m.status = text
	return m, nil
}

func (m Model) commitPrompt() (Model, tea.Cmd) {
	val := strings.TrimSpace(m.mut.promptBuf)
	if val == "" && !m.mut.allowEmpty {
		m.mut.inputErr = m.mut.promptLabel + " required"
		m.status = m.mut.inputErr
		return m, nil
	}
	m.mut.inputErr = ""
	switch m.mut.kind {
	case mutSet, mutTrait, mutTraitAdd:
		return m.commitValue(val)
	case mutCustom:
		return m.commitActionInput(val)
	case mutNew:
		if m.creatingForm() {
			return m.commitFormField(val)
		}
		return m, nil
	case mutCapture:
		return m.invokeAdd(val, m.mut.captureTo)
	case mutMove:
		m.mut.dest = val
		m.mut.dryRun = true
		if m.isMulti() {
			return m.invokeMoveBatch()
		}
		return m.invokeMove()
	case mutReclassify:
		return m.commitReclassifyField(val)
	case mutSchemaAddType:
		return m.commitSchemaAddTypePrompt(val)
	case mutSchemaAddField:
		return m.commitSchemaAddFieldPrompt(val)
	case mutSchemaAddTrait:
		return m.commitSchemaAddTraitPrompt(val)
	case mutSchemaRenameType:
		m.mut.newName = val
		m.mut.dryRun = true
		return m.invokeSchemaRenameType(false)
	case mutSchemaRenameField:
		m.mut.newName = val
		m.mut.dryRun = true
		return m.invokeSchemaRenameField(false)
	}
	return m, nil
}

func (m Model) applyConfirmed() (Model, tea.Cmd) {
	if m.mut.resultOnly {
		m.clearMut()
		m.overlay = overlayNone
		return m, nil
	}
	switch m.mut.kind {
	case mutNew:
		if m.mut.step == "cancel" {
			return m.abortCreateForm()
		}
	case mutDelete:
		m.mut.dryRun = false
		if m.isMulti() {
			return m.invokeDeleteBatch()
		}
		return m.invokeDelete()
	case mutMove:
		m.mut.dryRun = false
		if m.isMulti() {
			return m.invokeMoveBatch()
		}
		return m.invokeMove()
	case mutReclassify:
		m.mut.force = true
		if m.isMulti() {
			return m.invokeReclassifyBatch()
		}
		return m.invokeReclassify()
	case mutSet:
		if len(m.mut.boardOps) > 0 {
			return m.invokeBoardOps()
		}
		if m.mut.unsetOp {
			return m.invokeUnsetBatch()
		}
		return m.invokeSetBatch()
	case mutTrait:
		return m.invokeTraitBatch()
	case mutTraitAdd:
		return m.invokeTraitAddBatch()
	case mutSchemaRenameType:
		return m.invokeSchemaRenameType(true)
	case mutSchemaRenameField:
		return m.invokeSchemaRenameField(true)
	case mutCustom:
		m.mut.dryRun = false
		return m.invokeCustom(nil)
	}
	return m, nil
}

func (m Model) applyUnset() (Model, tea.Cmd) {
	if m.mut.kind != mutSet || strings.TrimSpace(m.mut.field) == "" {
		m.clearMut()
		m.overlay = overlayNone
		return m, nil
	}
	ref := m.mut.ref
	field := m.mut.field
	if m.mut.restoreID == "" {
		m.mut.restoreID = ref
	}
	return m.applyUnsetFields([]string{field})
}

func (m Model) onMutate(msg mutateMsg) (Model, tea.Cmd) {
	m.loading = false
	if msg.err != nil {
		m.errMsg = api.FormatError(msg.err)
		if msg.kind == mutNew && m.form.active() {
			m.form.err = m.errMsg
			m.overlay = overlayForm
			m.status = m.form.err
		}
		return m, nil
	}
	if len(msg.batch) > 0 {
		return m.onMutateBatch(msg)
	}
	if m.mut.kind != mutNone && m.mut.kind != msg.kind {
		return m, nil
	}
	switch msg.kind {
	case mutDelete:
		res, _ := msg.data.(*api.DeleteResult)
		if res != nil && (res.Preview || m.mut.dryRun) {
			n := res.BacklinkCount()
			id := m.mut.ref
			m.mut.dryRun = false
			return m.openConfirm(fmt.Sprintf("Move %s to trash? (%d backlinks) [enter/esc]", id, n))
		}
		return m.afterApplied("trashed " + m.mut.ref)
	case mutMove:
		res, _ := msg.data.(*api.MoveResult)
		if m.mut.dryRun && res != nil {
			if res.NeedsConfirm {
				m.mut.skipTypeCheck = true
				m.mut.dryRun = false
				return m.openConfirm(fmt.Sprintf("Move %s → %s needs confirm [enter/esc]", m.mut.ref, m.mut.dest))
			}
			m.mut.dryRun = false
			return m.openConfirm(fmt.Sprintf("Move %s → %s? (%d refs) [enter/esc]", m.mut.ref, m.mut.dest, res.UpdatedRefCount()))
		}
		dest := m.mut.dest
		m.mut.restoreID = dest
		return m.afterApplied("moved to " + dest)
	case mutReclassify:
		res, _ := msg.data.(*api.ReclassifyResult)
		if res != nil && res.NeedsConfirm && !m.mut.force {
			m.mut.force = true
			dropped := strings.Join(res.DroppedFields, ", ")
			if dropped == "" {
				dropped = res.Reason
			}
			return m.openConfirm(fmt.Sprintf("Reclassify drops %s [enter/esc]", dropped))
		}
		return m.afterApplied("reclassified " + m.mut.ref)
	case mutSchemaRenameType, mutSchemaRenameField:
		res, _ := msg.data.(*api.SchemaRenameResult)
		if res != nil && (res.Preview || m.mut.dryRun) {
			m.mut.dryRun = false
			text := fmt.Sprintf("%d changes", res.TotalChanges)
			if msg.kind == mutSchemaRenameType {
				text = fmt.Sprintf("%d changes, %d files to move [enter/esc]", res.TotalChanges, res.FilesToMove)
			} else {
				text += " [enter/esc]"
			}
			return m.openConfirm(text)
		}
		return m.afterApplied("renamed")
	case mutNew:
		res, _ := msg.data.(*api.NewObjectResult)
		id := m.mut.restoreID
		if res != nil && res.ID != "" {
			id = res.ID
			m.mut.restoreID = id
		}
		m.rememberNewOverlay(res)
		return m.afterApplied("created " + id)
	case mutSaveQuery:
		return m.afterApplied("saved views." + m.mut.viewName)
	case mutSchemaAddType:
		return m.afterApplied("added type " + m.mut.name)
	case mutSchemaAddField:
		return m.afterApplied("added field " + m.mut.fieldName)
	case mutSchemaAddTrait:
		return m.afterApplied("added trait " + m.mut.traitName)
	case mutSet:
		m.rememberSetOverlay(msg.data)
		return m.afterApplied("set " + m.mut.field)
	case mutTrait:
		m.rememberTraitOverlay(msg.data)
		return m.afterApplied("updated trait")
	case mutCapture:
		return m.afterApplied("captured")
	case mutTraitAdd:
		m.rememberTraitOverlay(msg.data)
		return m.afterApplied("added trait " + m.mut.traitName)
	}
	return m.afterApplied("ok")
}

func (m Model) afterApplied(status string) (Model, tea.Cmd) {
	restore := m.mut.restoreID
	openType := m.mut.openType
	kind := m.mut.kind
	view := m.mut.view
	viewName := m.mut.viewName
	cfgPath := strings.TrimSpace(m.cfgPath)
	after := m.mut.after
	if after == "" {
		after = config.AfterRefresh
	}
	m.overlay = overlayNone
	m.errMsg = ""
	m.status = status
	m.pendingStatus = status
	m.flash(toastOK, status)
	createMode := ""
	if kind == mutNew && restore != "" {
		createMode = m.afterCreateMode()
		path := ""
		for _, ov := range m.overlays {
			if ov.created != nil && ov.id == restore {
				path = ov.created.FilePath
				break
			}
		}
		m.created = createdToast{id: restore, path: path, typ: m.mut.objType}
		m.form = createForm{}
	}
	reloadSchema := kind == mutSchemaAddType || kind == mutSchemaAddField || kind == mutSchemaAddTrait ||
		kind == mutSchemaRenameType || kind == mutSchemaRenameField || kind == mutSaveQuery
	if kind == mutSaveQuery {
		if cfgPath == "" {
			m.clearMut()
			m.errMsg = "no config path"
			return m, nil
		}
		if err := config.UpsertView(cfgPath, viewName, view); err != nil {
			m.clearMut()
			m.errMsg = err.Error()
			return m, nil
		}
		m2, err := m.reloadConfig()
		m = m2
		if err != nil {
			m.clearMut()
			m.errMsg = err.Error()
			m.status = "config error; keeping last good"
			return m, nil
		}
		m.pendingOpenView = viewName
	}
	if openType != "" {
		m.pendingOpenType = openType
		reloadSchema = true
	}
	if p := m.focusedView(); p != nil {
		p.clearMarks()
	}
	m.clearMut()
	if reloadSchema && after != config.AfterExit {
		m.overlays = nil
		return m, fetchStartup(m.client, true)
	}
	m.dropQueryCache()
	m.applyOverlaysToPanes(restore)
	if restore != "" {
		for _, p := range m.panes {
			if p == nil {
				continue
			}
			p.restoreID = restore
			p.keepCursor = true
		}
	}
	if after == config.AfterExit {
		return m, tea.Quit
	}
	if kind == mutNew && restore != "" {
		switch createMode {
		case config.AfterCreateOpen:
			m2, openCmd := m.openNote(restore)
			m2, refresh := m2.liveRefetch(true)
			return m2, batchCmds([]tea.Cmd{openCmd, refresh})
		case config.AfterCreateEdit:
			m2, editCmd := m.openEditorPath(m.created.path, restore, 0)
			m2, refresh := m2.liveRefetch(true)
			return m2, batchCmds([]tea.Cmd{editCmd, refresh})
		}
	}
	if after == config.AfterNone {
		return m, nil
	}
	m, cmd := m.liveRefetch(true)
	return m, cmd
}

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
	c := m.client
	return m, runMut(c, mutNew, func(ctx context.Context) (any, error) {
		return c.NewObject(ctx, typeName, title, fields)
	})
}

func (m Model) invokeAdd(text, to string) (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	m.mut.kind = mutCapture
	c := m.client
	return m, runMut(c, mutCapture, func(ctx context.Context) (any, error) {
		return c.AddCapture(ctx, text, to)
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
