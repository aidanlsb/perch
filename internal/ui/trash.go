package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

type trashListMsg struct {
	result *api.TrashListResult
	err    error
}

func (m *Model) rememberLastTrash(ids []string) {
	out := make([]string, 0, len(ids))
	seen := map[string]struct{}{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	m.lastTrash = out
}

func trashAppliedStatus(ids []string) string {
	switch len(ids) {
	case 0:
		return "trashed"
	case 1:
		return "trashed " + ids[0] + "  u restore"
	default:
		return fmt.Sprintf("trashed %d  u restore", len(ids))
	}
}

func (m Model) restoreLastTrash() (Model, tea.Cmd) {
	if len(m.lastTrash) == 0 {
		m.status = "nothing to restore"
		return m, nil
	}
	ids := append([]string(nil), m.lastTrash...)
	m.mut = mutState{kind: mutRestore, ref: ids[0], restoreID: ids[0], dryRun: false, targets: ids}
	if len(ids) > 1 {
		return m.invokeRestoreBatch()
	}
	return m.invokeRestore()
}

func (m Model) startTrashView() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	m.status = "trash"
	return m, fetchTrashList(m.client)
}

func fetchTrashList(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("trash_list", time.Now())
		if c == nil {
			return trashListMsg{err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), perInvokeTimeout)
		defer cancel()
		res, err := c.TrashList(ctx, "", "")
		return trashListMsg{result: res, err: err}
	}
}

func (m Model) onTrashList(msg trashListMsg) (Model, tea.Cmd) {
	m.loading = false
	if msg.err != nil {
		m.errMsg = api.FormatError(msg.err)
		m.status = m.errMsg
		return m, nil
	}
	var items []api.TrashEntry
	if msg.result != nil {
		items = msg.result.Items
	}
	if len(items) == 0 {
		m.status = "trash empty"
		if m.mut.fromActions {
			fromNav := m.fromNav
			m2, cmd := m.openActionsPicker()
			m2.fromNav = fromNav
			m2.status = "trash empty"
			return m2, cmd
		}
		m.overlay = overlayNone
		return m, nil
	}
	return m.openTrashPicker(items)
}

func (m Model) openTrashPicker(items []api.TrashEntry) (Model, tea.Cmd) {
	m.overlay = overlayPicker
	m.pickerKind = pickerTrash
	m.pickerQ = ""
	m.pickerCur = 0
	picks := make([]pickItem, 0, len(items))
	for _, e := range items {
		sub := e.Kind
		if e.RestorePath != "" {
			if sub != "" {
				sub += " · "
			}
			sub += e.RestorePath
		}
		label := e.Reference
		if label == "" {
			label = e.TrashPath
		}
		picks = append(picks, pickItem{
			Kind:  pickerTrash,
			Label: label,
			Sub:   sub,
			ID:    e.Reference,
		})
	}
	m.pickerAll = picks
	m.refilterPicker()
	m.status = "trash"
	return m, nil
}

func (m Model) startRestore(ref string) (Model, tea.Cmd) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		m.status = "no trash item"
		return m, nil
	}
	fromActions := m.mut.fromActions
	m.mut = mutState{
		kind:        mutRestore,
		ref:         ref,
		restoreID:   ref,
		dryRun:      true,
		targets:     []string{ref},
		fromActions: fromActions,
	}
	return m.invokeRestore()
}

func (m Model) invokeRestore() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.loading = true
	ref := m.mut.ref
	confirm := !m.mut.dryRun
	c := m.client
	return m, runMut(c, mutRestore, func(ctx context.Context) (any, error) {
		return c.RestoreObject(ctx, ref, confirm)
	})
}

func (m Model) invokeRestoreBatch() (Model, tea.Cmd) {
	ids := m.mutIDs()
	confirm := !m.mut.dryRun
	c := m.client
	return m.invokeBatch(mutRestore, ids, func(ctx context.Context, id string) (any, error) {
		return c.RestoreObject(ctx, id, confirm)
	})
}
