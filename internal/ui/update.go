package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/editor"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/aidanlsb/perch/internal/md"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && keyIdent(k) == "ctrl+c" {
		return m, tea.Quit
	}
	m, cmd := m.update(msg)
	return m, batchCmds([]tea.Cmd{cmd, m.armChrome()})
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case chromeTickMsg:
		return m.onChromeTick()
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recomputeRegions()
		m.rerenderMarkdown()
		return m, nil
	case schemaMsg:
		return m.onSchema(msg)
	case vaultStatsMsg:
		return m.onVaultStats(msg)
	case revisionMsg:
		return m.onRevision(msg)
	case pollTickMsg:
		return m.onPollTick()
	case debounceMsg:
		return m.onDebounce(msg)
	case queryMsg:
		if msg.pane == inputRefPane && m.collectingActionInput() {
			if msg.err != nil {
				m.mut.inputErr = msg.err.Error()
				m.status = msg.err.Error()
				return m, nil
			}
			m.applyInputRefHits(msg.objects)
			return m, nil
		}
		return m.onQuery(msg)
	case readMsg:
		return m.onRead(msg)
	case searchMsg:
		return m.onSearch(msg)
	case dateMsg:
		return m.onDate(msg)
	case objectsMsg:
		return m.onObjects(msg)
	case prefetchMsg:
		return m.onPrefetch(msg)
	case editorDoneMsg:
		return m.onEditorDone(msg)
	case mutateMsg:
		return m.onMutate(msg)
	case dailyNoteMsg:
		return m.onDailyNote(msg)
	case trashListMsg:
		return m.onTrashList(msg)
	case tea.KeyMsg:
		return m.onKey(msg)
	}
	return m, nil
}

func (m Model) onSchema(msg schemaMsg) (Model, tea.Cmd) {
	m.applySession(msg.session)
	if msg.err != nil {
		m.loading = false
		if m.ready || msg.reload {
			m.pollFails++
			m.liveErr = liveErrRefresh
			return m, m.pollCmd()
		}
		m.errMsg = msg.err.Error()
		return m, nil
	}
	if msg.reload || m.ready {
		m.liveErr = ""
		m.pollFails = 0
		return m.reloadFromSchema(msg)
	}
	if msg.schema != nil {
		m.schema = *msg.schema
	}
	if msg.commands != nil {
		m.commands = msg.commands
	}
	m.applyRevision(msg.revision)
	m.ready = true
	m.loading = false
	m.needPrefetch = true
	m.corpusDone = false
	m.status = fmt.Sprintf("%d types", len(m.schema.Types))
	if m.cfg != nil {
		m.cfgWarnings = m.cfg.Validate(m.schema)
		if m.commands != nil {
			known := map[string]struct{}{}
			for _, c := range m.commands.Commands {
				if c.ID != "" {
					known[c.ID] = struct{}{}
				}
			}
			m.cfgWarnings = append(m.cfgWarnings, m.cfg.ValidateCommands(known)...)
		}
		if len(m.cfgWarnings) > 0 {
			m.status = "config: " + m.cfgWarnings[0]
		}
	}
	if m.open != "" {
		m, cmd := m.openNamed(m.open)
		return m, batchCmds([]tea.Cmd{cmd, m.pollCmd(), fetchVaultStats(m.client)})
	}
	m, cmd := m.openInitial()
	return m, batchCmds([]tea.Cmd{cmd, m.pollCmd(), fetchVaultStats(m.client)})
}

func (m Model) onVaultStats(msg vaultStatsMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		if m.vaultStats == nil {
			m.status = "vault_stats: " + msg.err.Error()
		}
		return m, nil
	}
	m.vaultStats = msg.stats
	return m, nil
}

func (m Model) openNamed(name string) (Model, tea.Cmd) {
	m.seedHomeUnder()
	if name == kindHome {
		return m, m.ensureCorpus()
	}
	if m.cfg != nil {
		if _, ok := m.cfg.Views[name]; ok {
			return m.loadNamedView(name)
		}
		if _, ok := m.cfg.Layouts[name]; ok {
			return m.loadNamedLayout(name)
		}
	}
	if q, ok := m.schema.Queries[name]; ok {
		if q.Name == "" {
			q.Name = name
		}
		return m.loadQueryWithInputs(&q, m.openInputs)
	}
	if _, ok := m.schema.Types[name]; ok && !m.cfg.OmitsType(name) {
		return m.loadType(name)
	}
	m.errMsg = "unknown target " + name
	return m.goHome()
}

// openInitial loads the first configured layout in file order. With no
// layouts, the first view (shown as a one-panel layout). With neither, Home.
// Schema type names are never chosen automatically. Home is always seeded at
// the bottom of the navigation stack so backing out lands there.
func (m Model) openInitial() (Model, tea.Cmd) {
	m.seedHomeUnder()
	if m.cfg != nil {
		if names := m.cfg.LayoutsInOrder(); len(names) > 0 {
			return m.loadNamedLayout(names[0])
		}
		if names := m.cfg.ViewsInOrder(); len(names) > 0 {
			return m.loadNamedView(names[0])
		}
	}
	return m, m.ensureCorpus()
}

func (m Model) isEmpty() bool {
	if m.screen == kindHome || m.screen == kindNote {
		return false
	}
	if m.currentLayout != "" || m.currentView != "" {
		return false
	}
	if len(m.panes) == 0 {
		return true
	}
	for _, p := range m.panes {
		if p == nil {
			continue
		}
		if p.viewName != "" || p.typeName != "" || p.sourceIsQuery || strings.TrimSpace(p.sourceQuery) != "" || strings.TrimSpace(p.sourceBase) != "" {
			return false
		}
	}
	return true
}

func (m Model) corpusCmd() tea.Cmd {
	return fetchObjectsPage(m.client, 0, objectsPageSize)
}

func (m Model) prefetchCmd() tea.Cmd {
	names := m.listedTypeNames()
	if len(names) == 0 {
		return nil
	}
	rest := names[1:]
	return fetchPrefetch(m.client, names[0], rest, m.queryLimit, m.schema.Types[names[0]])
}

func (m Model) onObjects(msg objectsMsg) (Model, tea.Cmd) {
	if msg.fallback || (msg.err != nil && len(msg.objects) == 0) {
		m.corpusDone = true
		m.corpusLoading = false
		return m, m.prefetchCmd()
	}
	m.mergeNotes(msg.objects)
	m.refreshTraitTitles()
	if m.overlay == overlayPicker && m.pickerKind == pickerNotes {
		m.rebuildNotePicks()
		m.refilterPicker()
	}
	if msg.hasMore && msg.nextOffset > msg.offset {
		return m, fetchObjectsPage(m.client, msg.nextOffset, objectsPageSize)
	}
	m.corpusDone = true
	m.corpusLoading = false
	return m, nil
}

func (m Model) onPrefetch(msg prefetchMsg) (Model, tea.Cmd) {
	m.mergeNotes(msg.objects)
	m.refreshTraitTitles()
	if len(msg.rest) == 0 {
		return m, nil
	}
	next := msg.rest[0]
	if _, ok := m.queryCache["type:"+next]; ok {
		return m, fetchPrefetch(m.client, "", msg.rest[1:], m.queryLimit, api.TypeSchema{})
	}
	return m, fetchPrefetch(m.client, next, msg.rest[1:], m.queryLimit, m.schema.Types[next])
}

func (m Model) onQuery(msg queryMsg) (Model, tea.Cmd) {
	p := m.paneForQuery(msg)
	if p == nil || p.gen != msg.gen {
		return m, nil
	}
	p.loading = false
	if msg.err != nil {
		if p.live {
			m.liveErr = liveErrRefresh
			p.live = false
			p.keepCursor = false
			return m, nil
		}
		m.errMsg = msg.err.Error()
		if msg.offset == 0 {
			p.objects = nil
			m.applyPaneFilter(p)
		}
		return m, nil
	}
	m.errMsg = ""
	if p.live {
		m.liveErr = ""
	}
	keep := p.keepCursor
	live := p.live
	m.pruneOverlays(msg.objects)
	if msg.typeName != "" {
		p.typeName = msg.typeName
	}
	page := m.applyCreatedOverlays(p, msg.objects)
	if msg.offset > 0 {
		p.objects = append(p.objects, page...)
		keep = true
	} else {
		p.objects = page
	}
	p.hasMore = msg.hasMore
	p.total = msg.total
	p.offset = msg.offset
	p.nextOffset = msg.nextOffset
	if msg.queryKind != "" {
		p.queryKind = msg.queryKind
	}
	if msg.vault != "" {
		m.vaultPath = msg.vault
	}
	if !keep {
		p.resetCursor()
	}
	ts := m.typeSchemaFor(p)
	m.refreshObjectTitles(p.objects, ts)
	m.resolveTraitTitles(p.objects)
	m.applyPaneFilter(p)
	m.restorePaneCursor(p)
	p.live = false
	m.mergeNotes(p.objects)
	if m.queryCache != nil {
		m.queryCache[cacheKey(p.sourceQuery, p.sourceInputs)] = queryCacheEntry{
			objects:    p.objects,
			typeName:   p.typeName,
			hasMore:    p.hasMore,
			total:      p.total,
			nextOffset: p.nextOffset,
		}
	}
	m.recomputeSearchHits()
	n := len(p.filtered)
	if live && m.pendingStatus != "" {
		m.status = m.pendingStatus
	} else {
		m.status = fmt.Sprintf("%d objects", n)
		if p.hasMore {
			m.status = fmt.Sprintf("%d of %d (truncated)  ctrl-f more", n, p.total)
		}
		m.pendingStatus = ""
	}
	var cmds []tea.Cmd
	var preview tea.Cmd
	m, preview = m.previewCmd()
	if preview != nil {
		cmds = append(cmds, preview)
	}
	m2, created := m.openCreatedIfMissing(p)
	m = m2
	if created != nil {
		cmds = append(cmds, created)
	}
	if m.needPrefetch {
		m.needPrefetch = false
		m.corpusLoading = true
		if c := m.corpusCmd(); c != nil {
			cmds = append(cmds, c)
		}
	}
	if p.bind == "" {
		m2, bound := m.refreshBoundOpts(p.id, keep, live)
		m = m2
		if bound != nil {
			cmds = append(cmds, bound)
		}
	}
	return m, batchCmds(cmds)
}

func (m *Model) paneForQuery(msg queryMsg) *viewState {
	if msg.pane != "" {
		if p := m.viewByID(msg.pane); p != nil {
			return p
		}
	}
	for _, p := range m.panes {
		if p.gen == msg.gen {
			return p
		}
	}
	if len(m.panes) == 1 {
		return m.panes[0]
	}
	return nil
}

func (m Model) onRead(msg readMsg) (Model, tea.Cmd) {
	if msg.purpose == "preview" || msg.purpose == "backlink" {
		return m.onPreviewRead(msg)
	}
	if msg.gen != m.gen {
		return m, nil
	}
	m.loading = false
	if msg.err != nil {
		if msg.live {
			m.liveErr = liveErrRefresh
			return m, nil
		}
		m.errMsg = msg.err.Error()
		return m, nil
	}
	m.errMsg = ""
	if msg.live {
		m.liveErr = ""
	}
	scroll, link, back := m.noteScroll, m.linkIdx, m.backIdx
	m.note = msg.result
	if msg.result != nil && m.readCache != nil {
		m.readCache[msg.result.ObjectID] = msg.result
	}
	if msg.vault != "" {
		m.vaultPath = msg.vault
	}
	m.noteDoc = frontmatter.Split(msg.result.Content)
	width := m.noteBodyWidth()
	m.noteBody = md.Render(m.noteDoc.Body, width)
	if msg.keep {
		m.noteScroll = scroll
		m.linkIdx = clamp(link, 0, max(0, len(msg.result.Links)-1))
		m.backIdx = clamp(back, 0, max(0, len(msg.result.Backlinks)-1))
	} else if m.restoreNoteFrame(msg.result) {
		if !msg.live {
			m.screen = kindNote
		}
	} else {
		m.noteScroll = mapSourceSpan(msg.result.Content, m.noteBody, m.currentNoteLine(), m.anchorNeedles()...).scroll
		m.linkIdx = 0
		m.backIdx = 0
		if !msg.live {
			m.ensureNoteFrame(msg.result.ObjectID, m.currentNoteLine())
			m.screen = kindNote
			m.pane = paneMain
			if len(msg.result.Links) == 0 && len(msg.result.Backlinks) > 0 {
				m.pane = paneBacklinks
			}
		}
	}
	m.status = msg.result.ObjectID
	return m, m.backlinkPreviewCmd()
}

func (m Model) onSearch(msg searchMsg) (Model, tea.Cmd) {
	if m.overlay != overlayPicker || (m.pickerKind != pickerNotes && m.pickerKind != pickerSearch) {
		if msg.gen != m.gen {
			return m, nil
		}
		return m, nil
	}
	if msg.query != strings.TrimSpace(m.pickerQ) {
		return m, nil
	}
	if msg.err != nil {
		m.errMsg = msg.err.Error()
		return m, nil
	}
	if msg.result == nil {
		return m, nil
	}
	if m.pickerKind == pickerSearch {
		m.applySearchHits(msg.result)
		return m, nil
	}
	for _, hit := range msg.result.Items {
		id := hit.ObjectID
		if hit.IsSection && hit.FileObjectID != "" {
			id = hit.FileObjectID
		}
		if id == "" {
			continue
		}
		obj := api.Object{ID: id, Title: hit.Title, FilePath: hit.FilePath}
		if existing, ok := m.noteIndex[id]; ok {
			obj = existing
			if obj.Title == "" {
				obj.Title = hit.Title
			}
		}
		m.noteIndex[id] = obj
	}
	m.rebuildNotePicks()
	m.refilterPicker()
	return m, nil
}

func (m Model) dismissOverlay() (Model, tea.Cmd) {
	m.clearMut()
	m.overlay = overlayNone
	m.datePurpose = ""
	m.fromNav = false
	m.fromQueries = false
	if m.isEmpty() && m.screen != kindHome {
		return m.goHome()
	}
	return m, nil
}

func (m Model) refresh() (Model, tea.Cmd) {
	if m.cfgPath != "" {
		m2, err := m.reloadConfig()
		m = m2
		if err != nil {
			m.errMsg = err.Error()
			m.status = "config error; keeping last good"
		}
	}
	if m.screen == kindNote && m.note != nil {
		if m.readCache != nil {
			delete(m.readCache, m.note.ObjectID)
		}
		gen := m.nextGen()
		m.loading = true
		return m, batchCmds([]tea.Cmd{fetchStartup(m.client, true), fetchRead(m.client, gen, m.note.ObjectID, "note")})
	}
	if len(m.panes) == 0 {
		return m, fetchStartup(m.client, true)
	}
	m.dropQueryCache()
	var cmds []tea.Cmd
	cmds = append(cmds, fetchStartup(m.client, true))
	for _, p := range m.panes {
		sel := ""
		if p.bind != "" {
			if d := m.viewByID(p.bind); d != nil {
				sel = d.selectedID()
			}
		}
		var cmd tea.Cmd
		m, cmd = m.startPaneQuery(p, sel)
		cmds = append(cmds, cmd)
	}
	return m, batchCmds(cmds)
}

func (m *Model) applySession(sess *api.Session) {
	if sess != nil {
		m.session = sess
		if strings.TrimSpace(sess.VaultPath) != "" {
			m.vaultPath = sess.VaultPath
		}
		if n := sess.DisplayName(); n != "" {
			m.vaultName = n
		}
		if strings.TrimSpace(sess.Editor) != "" {
			m.editor = sess.Editor
		}
		if strings.TrimSpace(sess.EditorMode) != "" {
			m.editorMode = sess.EditorMode
		}
		if sess.Daily != nil {
			m.daily = sess.Daily
		}
	}
	if strings.TrimSpace(m.editor) == "" {
		m.editor = editor.Resolve("")
	}
}
