package ui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) pickerEscape() (Model, tea.Cmd) {
	if m.mut.kind != mutNone && m.pickerKind != pickerNav {
		return m.mutStepBack()
	}
	if m.pickerKind == pickerTrash && m.mut.fromActions {
		fromNav := m.fromNav
		m.mut.fromActions = false
		m2, cmd := m.openActionsPicker()
		m2.fromNav = fromNav
		return m2, cmd
	}
	if m.fromNav && (m.pickerKind == pickerViews || m.pickerKind == pickerTypes || m.pickerKind == pickerQueries || m.pickerKind == pickerNotes || m.pickerKind == pickerSearch || m.pickerKind == pickerActions || m.pickerKind == pickerTrash) {
		m.fromNav = false
		m.clearMut()
		return m.openNavPicker()
	}
	m.fromNav = false
	m.overlay = overlayNone
	return m, nil
}

func (m Model) argsEscape() (Model, tea.Cmd) {
	if m.argsIdx > 0 {
		name := m.argsNames[m.argsIdx]
		m.argsVals[name] = m.argsBuf
		m.argsIdx--
		prev := m.argsNames[m.argsIdx]
		m.argsBuf = m.argsVals[prev]
		return m, nil
	}
	if m.fromQueries {
		fromNav := m.fromNav
		m.fromQueries = false
		m.argsQuery = nil
		m.argsBuf = ""
		m.overlay = overlayNone
		m, cmd := m.openQueryPicker()
		m.fromNav = fromNav
		return m, cmd
	}
	m.argsQuery = nil
	m.argsBuf = ""
	m.fromQueries = false
	return m.dismissOverlay()
}

func (m Model) promptEscape() (Model, tea.Cmd) {
	if m.mut.kind != mutNone {
		return m.mutStepBack()
	}
	return m.dismissOverlay()
}

func (m Model) confirmEscape() (Model, tea.Cmd) {
	if m.mut.resultOnly {
		m.clearMut()
		m.overlay = overlayNone
		return m, nil
	}
	if m.mut.kind != mutNone {
		return m.mutStepBack()
	}
	return m.dismissOverlay()
}

func (m Model) dateEscape() (Model, tea.Cmd) {
	if m.datePurpose == "input" && m.mut.kind != mutNone {
		return m.mutStepBack()
	}
	if (m.datePurpose == "value" || m.datePurpose == "form") && m.mut.kind != mutNone {
		return m.mutStepBack()
	}
	if m.fromNav && m.datePurpose != "value" && m.datePurpose != "input" && m.datePurpose != "form" {
		m.fromNav = false
		return m.openNavPicker()
	}
	return m.dismissOverlay()
}

func (m Model) mutStepBack() (Model, tea.Cmd) {
	switch m.mut.kind {
	case mutSet:
		if m.overlay == overlayConfirm && !m.mut.unsetOp && len(m.mut.boardOps) == 0 {
			return m.openValueWidget()
		}
		if m.mut.step == stepValue || m.mut.step == stepDate {
			obj := m.mutObject()
			if obj == nil {
				return m.abortMut()
			}
			ts := m.schema.Types[obj.Type]
			if ts.Name == "" {
				ts = m.schema.Types[m.mut.objType]
			}
			return m.openFieldPicker(*obj, ts)
		}
		return m.abortMut()
	case mutTrait:
		if m.overlay == overlayConfirm {
			return m.openValueWidget()
		}
		return m.abortMut()
	case mutNew:
		if m.creatingForm() {
			if m.overlay == overlayConfirm && m.mut.step == stepCancel {
				return m.showCreateForm()
			}
			if m.overlay != overlayForm {
				return m.showCreateForm()
			}
			return m.cancelCreateForm()
		}
		return m.stepBackNew()
	case mutTraitAdd:
		if m.mut.step == stepValue {
			return m.openTraitPicker(nil)
		}
		return m.abortMut()
	case mutReclassify:
		return m.stepBackReclassify()
	case mutSchemaAddType:
		return m.stepBackSchemaAddType()
	case mutSchemaAddField:
		return m.stepBackSchemaAddField()
	case mutSchemaAddTrait:
		return m.stepBackSchemaAddTrait()
	case mutSchemaRenameType:
		if m.mut.step == stepNew {
			m.mut.step = stepType
			return m.openMutTypePicker()
		}
		return m.abortMut()
	case mutSchemaRenameField:
		if m.mut.step == stepNew {
			return m.openRenameFieldPicker(m.mut.typeName)
		}
		if m.mut.step == stepField {
			m.mut.step = stepType
			return m.openMutTypePicker()
		}
		return m.abortMut()
	case mutSchemaRemoveType, mutSchemaRemoveTrait:
		return m.abortMut()
	case mutRemoveQuery:
		fromNav := m.fromNav
		m.clearMut()
		m.overlay = overlayNone
		m2, cmd := m.openQueryPicker()
		m2.fromNav = fromNav
		return m2, cmd
	case mutSchemaRemoveField:
		if m.overlay == overlayConfirm {
			return m.openRenameFieldPicker(m.mut.typeName)
		}
		if m.mut.step == stepField {
			m.mut.step = stepType
			return m.openMutTypePicker()
		}
		return m.abortMut()
	case mutMove, mutDelete, mutRestore, mutSaveQuery:
		return m.abortMut()
	case mutCustom:
		if m.collectingActionInput() && m.mut.inputIdx > 0 {
			m.mut.inputIdx--
			m.mut.inputErr = ""
			return m.nextActionInput()
		}
		return m.abortMut()
	}
	return m.abortMut()
}

func (m Model) abortMut() (Model, tea.Cmd) {
	fromActions := m.mut.fromActions
	fromWhich := m.mut.fromWhich
	m.form = createForm{}
	m.clearMut()
	m.overlay = overlayNone
	m.datePurpose = ""
	m.datePick = datePicker{}
	switch fromWhich {
	case whichNew:
		return m.openNewLeader()
	case whichSchema:
		return m.openSchemaLeader()
	}
	if fromActions {
		return m.openActionsPicker()
	}
	return m, nil
}

func (m Model) stepBackNew() (Model, tea.Cmd) {
	if m.mut.pickedType && m.mut.fromWhich == whichNew {
		m.form = createForm{}
		m.mut.objType = ""
		m.mut.pickedType = false
		m.mut.step = stepType
		return m.openCreateTypePicker()
	}
	return m.abortMut()
}

func (m Model) stepBackReclassify() (Model, tea.Cmd) {
	switch m.mut.step {
	case stepValue, stepField:
		if m.mut.needIdx > 0 {
			m.mut.needIdx--
			name := m.mut.need[m.mut.needIdx]
			delete(m.mut.fields, name)
			return m.nextReclassifyField()
		}
		m.mut.step = stepType
		return m.openMutTypePicker()
	default:
		return m.abortMut()
	}
}

func (m Model) stepBackSchemaAddType() (Model, tea.Cmd) {
	switch m.mut.step {
	case stepDefaultPath:
		m.mut.step = stepNameField
		return m.openPrompt("name-field (empty skip)", m.mut.nameField, true)
	case stepNameField:
		m.mut.step = stepName
		return m.openPrompt("type name", m.mut.name, false)
	default:
		return m.abortMut()
	}
}

func (m Model) stepBackSchemaAddField() (Model, tea.Cmd) {
	switch m.mut.step {
	case stepDefault:
		return m.promptRequired()
	case stepRequired:
		base := m.mut.fieldType
		if base == "enum" || base == "enum[]" {
			m.mut.step = stepValues
			return m.openPrompt("enum values (comma-separated)", m.mut.fieldValues, false)
		}
		if base == "ref" || base == "ref[]" {
			m.mut.step = stepTarget
			return m.openMutTypePicker()
		}
		m.mut.step = stepFieldType
		return m.openChoicePicker("field type", schemaFieldTypes, stepFieldType)
	case stepValues, stepTarget:
		m.mut.step = stepFieldType
		return m.openChoicePicker("field type", schemaFieldTypes, stepFieldType)
	case stepFieldType:
		m.mut.step = stepFieldName
		return m.openPrompt("field name", m.mut.fieldName, false)
	case stepFieldName:
		m.mut.step = stepType
		return m.openMutTypePicker()
	default:
		return m.abortMut()
	}
}

func (m Model) stepBackSchemaAddTrait() (Model, tea.Cmd) {
	switch m.mut.step {
	case stepDefault:
		if m.mut.fieldType == "enum" {
			m.mut.step = stepValues
			return m.openPrompt("enum values (comma-separated)", m.mut.fieldValues, false)
		}
		return m.openChoicePicker("trait type", schemaTraitTypes, stepTraitType)
	case stepValues, stepTraitType:
		m.mut.step = stepName
		return m.openPrompt("trait name", m.mut.traitName, false)
	default:
		return m.abortMut()
	}
}
