package ui

import (
	"strings"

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
	mutMove              mutKind = "move"
	mutReclassify        mutKind = "reclassify"
	mutDelete            mutKind = "delete"
	mutRestore           mutKind = "restore"
	mutSchemaAddType     mutKind = "schema_add_type"
	mutSchemaAddField    mutKind = "schema_add_field"
	mutSchemaAddTrait    mutKind = "schema_add_trait"
	mutSchemaRenameType  mutKind = "schema_rename_type"
	mutSchemaRenameField mutKind = "schema_rename_field"
	mutSchemaRemoveType  mutKind = "schema_remove_type"
	mutSchemaRemoveField mutKind = "schema_remove_field"
	mutSchemaRemoveTrait mutKind = "schema_remove_trait"
	mutSaveQuery         mutKind = "save_query"
	mutRemoveQuery       mutKind = "remove_query"
	mutCustom            mutKind = "custom"
	mutTraitAdd          mutKind = "trait_add"
)

type mutStep string

const (
	stepValue       mutStep = "value"
	stepDate        mutStep = "date"
	stepCancel      mutStep = "cancel"
	stepNew         mutStep = "new"
	stepType        mutStep = "type"
	stepField       mutStep = "field"
	stepNameField   mutStep = "name-field"
	stepName        mutStep = "name"
	stepValues      mutStep = "values"
	stepTarget      mutStep = "target"
	stepFieldType   mutStep = "field-type"
	stepFieldName   mutStep = "field-name"
	stepForm        mutStep = "form"
	stepEdit        mutStep = "edit"
	stepInput       mutStep = "input"
	stepDefaultPath mutStep = "default-path"
	stepDefault     mutStep = "default"
	stepRequired    mutStep = "required"
	stepTrait       mutStep = "trait"
	stepTraitType   mutStep = "trait-type"
	stepDest        mutStep = "dest"
)

const unsetPickID = "__unset__"

type mutState struct {
	kind          mutKind
	step          mutStep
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
		if m.mut.optional && m.mut.kind == mutSet && m.mut.step == stepValue {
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
		if m.mut.step == stepCancel {
			return m.abortCreateForm()
		}
	case mutDelete:
		m.mut.dryRun = false
		if m.isMulti() {
			return m.invokeDeleteBatch()
		}
		return m.invokeDelete()
	case mutRestore:
		m.mut.dryRun = false
		if m.isMulti() {
			return m.invokeRestoreBatch()
		}
		return m.invokeRestore()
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
	case mutSchemaRemoveType:
		return m.invokeSchemaRemoveType()
	case mutSchemaRemoveField:
		return m.invokeSchemaRemoveField()
	case mutSchemaRemoveTrait:
		return m.invokeSchemaRemoveTrait()
	case mutRemoveQuery:
		return m.invokeRemoveQuery()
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
