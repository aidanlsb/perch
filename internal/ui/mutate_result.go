package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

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
		ids := m.mut.targets
		if len(ids) == 0 && m.mut.ref != "" {
			ids = []string{m.mut.ref}
		}
		m.rememberLastTrash(ids)
		return m.afterApplied(trashAppliedStatus(m.lastTrash))
	case mutRestore:
		res, _ := msg.data.(*api.RestoreResult)
		if res != nil && (res.Preview || m.mut.dryRun) {
			m.mut.dryRun = false
			path := res.RestorePath
			if path == "" {
				path = res.Reference
			}
			if path == "" {
				path = m.mut.ref
			}
			return m.openConfirm(fmt.Sprintf("Restore %s → %s? [enter/esc]", m.mut.ref, path))
		}
		m.lastTrash = nil
		return m.afterApplied("restored " + m.mut.ref)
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
	case mutSchemaRemoveType:
		return m.afterApplied("removed type " + m.mut.name)
	case mutSchemaRemoveField:
		return m.afterApplied("removed field " + m.mut.field)
	case mutSchemaRemoveTrait:
		return m.afterApplied("removed trait " + m.mut.traitName)
	case mutRemoveQuery:
		return m.afterApplied("removed query " + m.mut.name)
	case mutSet:
		m.rememberSetOverlay(msg.data)
		return m.afterApplied("set " + m.mut.field)
	case mutTrait:
		m.rememberTraitOverlay(msg.data)
		return m.afterApplied("updated trait")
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
		kind == mutSchemaRenameType || kind == mutSchemaRenameField ||
		kind == mutSchemaRemoveType || kind == mutSchemaRemoveField || kind == mutSchemaRemoveTrait ||
		kind == mutSaveQuery || kind == mutRemoveQuery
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
