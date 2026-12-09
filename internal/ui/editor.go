package ui

import (
	"strings"

	"github.com/aidanlsb/perch/internal/editor"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) onEditorDone(msg editorDoneMsg) (Model, tea.Cmd) {
	if msg.config {
		return m.onConfigEditorDone(msg)
	}
	if msg.err != nil {
		m.errMsg = msg.err.Error()
	}
	if m.screen == kindNote && msg.objectID != "" {
		gen := m.nextGen()
		m.loading = true
		m.status = "refreshing…"
		return m, fetchRead(m.client, gen, msg.objectID, "note")
	}
	if m.screen == kindBrowse {
		return m.refresh()
	}
	return m, nil
}

func (m Model) editorTarget() (path, objectID string, line int, err error) {
	if m.screen == kindNote && m.note != nil {
		path, err = editor.FilePath(m.vaultPath, m.note.Path)
		objectID = m.note.ObjectID
		line = m.currentNoteLine()
		return path, objectID, line, err
	}
	if m.previewOn && m.focus == focusPreview && m.preview != nil {
		path, err = editor.FilePath(m.vaultPath, m.preview.Path)
		objectID = m.preview.ObjectID
		line = m.previewLine
		return path, objectID, line, err
	}
	if obj := m.selectedObject(); obj != nil {
		path, err = editor.FilePath(m.vaultPath, obj.FilePath)
		objectID = obj.OpenRef()
		line = obj.Line
		if path == "" && objectID != "" && err == nil {
			if rd, ok := m.readCache[objectID]; ok {
				path, err = editor.FilePath(m.vaultPath, rd.Path)
			}
		}
	}
	return path, objectID, line, err
}

func (m Model) openEditor() (Model, tea.Cmd) {
	path, objectID, line, err := m.editorTarget()
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	return m.openEditorPath(path, objectID, line)
}

func (m Model) openEditorPath(path, objectID string, line int) (Model, tea.Cmd) {
	if strings.TrimSpace(path) == "" && strings.TrimSpace(objectID) != "" {
		var err error
		path, err = editor.FilePath(m.vaultPath, objectID)
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
	}
	ed := editor.Resolve(m.editor)
	cmd, err := editor.CommandLine(ed, path, line)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	if editor.ShouldSuspend(ed, m.editorMode) {
		return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return editorDoneMsg{err: err, objectID: objectID}
		})
	}
	return m, func() tea.Msg {
		if err := cmd.Start(); err != nil {
			return editorDoneMsg{err: err, objectID: objectID}
		}
		return editorDoneMsg{objectID: objectID}
	}
}
