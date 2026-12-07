package ui

import (
	"fmt"
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/editor"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/aidanlsb/perch/internal/layout"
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
		return m, batchCmds([]tea.Cmd{cmd, m.pollCmd()})
	}
	m, cmd := m.openInitial()
	return m, batchCmds([]tea.Cmd{cmd, m.pollCmd()})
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
	if _, ok := m.schema.Types[name]; ok && name != "section" {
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
	names := m.schema.SortedTypeNames()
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
		p.objects = nil
		p.applyFilterAndGroup(m.typeSchemaFor(p))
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
	p.objects = m.applyCreatedOverlays(p, msg.objects)
	p.hasMore = msg.hasMore
	p.total = msg.total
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
	if len(p.listFields) == 0 {
		p.listFields = defaultFields(ts)
		p.spec.Fields = p.listFields
	}
	m.refreshObjectTitles(p.objects, ts)
	m.resolveTraitTitles(p.objects)
	p.applyFilterAndGroup(ts)
	m.restorePaneCursor(p)
	p.live = false
	m.mergeNotes(p.objects)
	if m.queryCache != nil {
		m.queryCache[cacheKey(p.sourceQuery, p.sourceInputs)] = queryCacheEntry{
			objects:  p.objects,
			typeName: p.typeName,
			hasMore:  p.hasMore,
			total:    p.total,
		}
	}
	m.recomputeSearchHits()
	n := len(p.filtered)
	if live && m.pendingStatus != "" {
		m.status = m.pendingStatus
	} else {
		m.status = fmt.Sprintf("%d objects", n)
		if p.hasMore {
			m.status = fmt.Sprintf("%d of %d (truncated)", n, p.total)
		}
		m.pendingStatus = ""
	}
	var cmds []tea.Cmd
	var preview tea.Cmd
	m, preview = m.maybeTraitPreview(p)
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

func (m Model) onPreviewRead(msg readMsg) (Model, tea.Cmd) {
	if msg.purpose == "backlink" {
		if msg.result != nil && m.readCache != nil {
			m.readCache[msg.result.ObjectID] = msg.result
		}
		return m, nil
	}
	if msg.id != "" && msg.id != m.previewID {
		return m, nil
	}
	m.previewLoading = false
	if msg.err != nil {
		if msg.live {
			m.liveErr = liveErrRefresh
			return m, nil
		}
		m.preview = nil
		m.previewBody = styleErr.Render(msg.err.Error())
		return m, nil
	}
	if msg.result != nil {
		if m.readCache != nil {
			m.readCache[msg.result.ObjectID] = msg.result
		}
		scroll := m.previewScroll
		m.setPreview(msg.result)
		if msg.keep {
			m.previewScroll = scroll
		}
		if msg.vault != "" {
			m.vaultPath = msg.vault
		}
		if msg.live {
			m.liveErr = ""
		}
	}
	return m, nil
}

func (m *Model) setPreview(rd *api.ReadResult) {
	m.preview = rd
	m.previewDoc = frontmatter.Split(rd.Content)
	w := m.previewRenderWidth()
	m.previewWidth = w
	m.previewBody = md.Render(m.previewDoc.Body, w)
	m.applyPreviewScroll()
}

func (m Model) previewRenderWidth() int {
	pw := m.previewPaneWidth()
	if pw <= 0 {
		if m.zoomed && m.zoomTarget() == focusPreview {
			pw = max(1, m.width)
		} else {
			pw = max(previewMinW, m.width*2/5)
		}
	}
	return max(20, pw-2)
}

func (m *Model) applyPreviewScroll() {
	if m.preview == nil {
		m.previewScroll = 0
		return
	}
	span := mapSourceSpan(m.preview.Content, m.previewBody, m.previewLine, m.anchorNeedles()...)
	n := strings.Count(m.previewBody, "\n") + 1
	m.previewScroll = span.scrollInView(m.previewBodyHeight(), n)
}

func (m Model) previewBodyHeight() int {
	h := m.height - 4
	h -= 3
	return max(1, h)
}

func (m *Model) rerenderMarkdown() {
	if m.note != nil {
		m.noteBody = md.Render(m.noteDoc.Body, m.noteBodyWidth())
	}
	if m.preview == nil {
		return
	}
	w := m.previewRenderWidth()
	if w != m.previewWidth || m.previewBody == "" {
		m.previewWidth = w
		m.previewBody = md.Render(m.previewDoc.Body, w)
	}
	m.applyPreviewScroll()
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

func (m Model) onKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.overlay {
	case overlayHelp:
		return m.keysHelp(msg)
	case overlaySearch:
		return m.keysSearch(msg)
	case overlayPicker:
		return m.keysPicker(msg)
	case overlayDate:
		return m.keysDate(msg)
	case overlayRQL:
		return m.keysRQL(msg)
	case overlayArgs:
		return m.keysArgs(msg)
	case overlaySave:
		return m.keysSave(msg)
	case overlayPrompt:
		return m.keysPrompt(msg)
	case overlayConfirm:
		return m.keysConfirm(msg)
	case overlayWhich:
		return m.keysWhich(msg)
	case overlayForm:
		return m.keysForm(msg)
	}
	if m.created.id != "" {
		switch key {
		case "enter":
			id := m.created.id
			m.created = createdToast{}
			return m.openNote(id)
		case "e":
			id := m.created.id
			path := m.created.path
			m.created = createdToast{}
			return m.openEditorPath(path, id, 0)
		default:
			m.created = createdToast{}
		}
	}
	if m.pending == "space" {
		return m.keysLeader(msg)
	}
	if key == "q" {
		return m, tea.Quit
	}
	if key == "e" {
		return m.openEditor()
	}
	if key == "?" {
		m.overlay = overlayHelp
		m.helpOff = 0
		return m, nil
	}
	if isSlash(msg) {
		if m.screen == kindHome {
			return m.openSearchPicker()
		}
		return m.startSearch()
	}
	if m.screen == kindHome {
		return m.keysHome(msg)
	}
	if m.screen == kindNote {
		return m.keysNote(msg)
	}
	return m.keysBrowse(msg)
}

func (m Model) keysHelp(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "?", "esc", "q":
		m.overlay = overlayNone
		return m, nil
	case "j", "down":
		m.helpOff++
	case "k", "up":
		if m.helpOff > 0 {
			m.helpOff--
		}
	case "ctrl+d":
		m.helpOff += m.pageSize()
	case "ctrl+u":
		m.helpOff = max(0, m.helpOff-m.pageSize())
	case "g":
		m.helpOff = 0
	case "G":
		m.helpOff = 1 << 20
	}
	return m, nil
}

func (m Model) startLeader() (Model, tea.Cmd) {
	m.pending = "space"
	return m, nil
}

func (m Model) keysLeader(msg tea.KeyMsg) (Model, tea.Cmd) {
	m.pending = ""
	if isSlash(msg) {
		return m.startSearch()
	}
	if isSpace(msg) {
		return m.openNavPicker()
	}
	key := keyIdent(msg)
	switch key {
	case "h":
		return m.goHome()
	case "t":
		return m.openTypePicker()
	case "d":
		return m.openDatePicker()
	case "q":
		return m.openQueryPicker()
	case "v", "l":
		return m.openViewsPicker()
	case "f":
		return m.openNotesPicker()
	case "s":
		return m.openSearchPicker()
	case "a":
		return m.openActionsPicker()
	case "n":
		return m.openNewLeader()
	case "S":
		return m.openSchemaLeader()
	case ",":
		return m.openConfigAtView()
	case "esc":
		return m, nil
	}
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

func (m Model) keysTraitFast() (Model, tea.Cmd) {
	objs := m.actionObjects()
	if len(objs) == 0 {
		m.status = "not a trait"
		return m, nil
	}
	if !allTraits(objs) {
		m.status = "not a trait"
		return m, nil
	}
	return m.startTraitFast(objs[0])
}

func (m Model) keysRQL(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc":
		m.rql = ""
		return m.dismissOverlay()
	case "enter":
		q := strings.TrimSpace(m.rql)
		m.overlay = overlayNone
		if q == "" {
			return m, nil
		}
		return m.loadRQL(q)
	case "backspace":
		m.rql = dropLastRune(m.rql)
		return m, nil
	}
	if text := typedText(msg); text != "" {
		m.rql += text
	}
	return m, nil
}

func (m Model) keysSearch(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	switch key {
	case "esc":
		m.searchQ = ""
		m.searchHits = nil
		m.overlay = overlayNone
		m.applyFilterAndGroup()
		return m, nil
	case "enter":
		m.overlay = overlayNone
		m.jumpSearchFirst()
		return m, nil
	case "backspace":
		m.searchQ = dropLastRune(m.searchQ)
		m.jumpSearchFirst()
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	if text := typedText(msg); text != "" {
		m.searchQ += text
		m.jumpSearchFirst()
	}
	return m, nil
}

func (m Model) keysBrowse(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if m.pending == "ctrlw" {
		return m.keysCtrlW(msg)
	}
	if m.pending == "g" {
		m.pending = ""
		if key == "g" {
			m.moveToStart()
			return m.afterMove()
		}
		if key == "h" {
			return m.goHome()
		}
	}
	if isSlash(msg) {
		return m.startSearch()
	}
	if isSpace(msg) {
		return m.startLeader()
	}
	if m2, cmd, ok := m.keysSelect(key); ok {
		return m2, cmd
	}
	if act, ok := m.actionByKey(key); ok {
		return m.runViewAction(act)
	}
	switch key {
	case "esc":
		return m.browseUnwind("esc")
	case "backspace":
		return m.browseUnwind("backspace")
	case "[", "ctrl+o":
		return m.historyGo(-1)
	case "]", "ctrl+i":
		return m.historyGo(1)
	case "ctrl+p":
		return m.openNotesPicker()
	case ",":
		return m.openConfigAtView()
	case "S":
		return m.startSaveView()
	case "s":
		return m.startSet()
	case "x":
		return m.keysTraitFast()
	case "H":
		return m.moveBoardCard(-1)
	case "L":
		return m.moveBoardCard(1)
	case "n":
		m.jumpSearch(1)
		return m.afterMove()
	case "N":
		m.jumpSearch(-1)
		return m.afterMove()
	case ".":
		return m.cycleGroup()
	case "p":
		return m.togglePreview()
	case ":":
		m.overlay = overlayRQL
		m.rql = ""
		return m, nil
	case "r":
		return m.refresh()
	case "enter":
		return m.enterBrowse()
	case "tab":
		return m.cycleFocus(1), nil
	case "shift+tab":
		return m.cycleFocus(-1), nil
	case "ctrl+w":
		m.pending = "ctrlw"
		return m, nil
	case "ctrl+h":
		return m.moveFocus(-1, 0), nil
	case "ctrl+j":
		return m.moveFocus(0, 1), nil
	case "ctrl+k":
		return m.moveFocus(0, -1), nil
	case "ctrl+l":
		return m.moveFocus(1, 0), nil
	case "j", "down":
		if m.focus == focusPreview {
			m.previewScroll++
			return m, nil
		}
		m.move(1)
		return m.afterMove()
	case "k", "up":
		if m.focus == focusPreview {
			if m.previewScroll > 0 {
				m.previewScroll--
			}
			return m, nil
		}
		m.move(-1)
		return m.afterMove()
	case "g":
		m.pending = "g"
		return m, nil
	case "G":
		if m.focus == focusPreview {
			m.previewScroll = 1 << 20
			return m, nil
		}
		m.moveToEnd()
		return m.afterMove()
	case "ctrl+d":
		m.move(m.pageSize())
		return m.afterMove()
	case "ctrl+u":
		m.move(-m.pageSize())
		return m.afterMove()
	case "h", "left":
		return m.keyH()
	case "l", "right":
		return m.keyL()
	}
	return m, nil
}

func (m Model) browseUnwind(key string) (Model, tea.Cmd) {
	if key == "esc" {
		if p := m.focusedView(); p != nil && p.hasMarks() {
			p.clearMarks()
			return m, nil
		}
	}
	if key == "esc" && m.searchQ != "" {
		m.searchQ = ""
		m.searchHits = nil
		m.applyFilterAndGroup()
		return m, nil
	}
	if m.focus == focusPreview {
		m.focusMainArea()
		return m, nil
	}
	if m.zoomed {
		m.zoomed = false
		return m, nil
	}
	if p := m.focusedView(); p != nil && p.bind != "" {
		if d := m.viewByID(p.bind); d != nil {
			m.setFocus(d.id)
			return m, nil
		}
	}
	return m.historyGo(-1)
}

func (m Model) enterBrowse() (Model, tea.Cmd) {
	if tgt := m.boundTarget(m.focus); tgt != "" {
		m.setFocus(tgt)
		return m, nil
	}
	return m.openSelectedNote()
}

func (m Model) keyH() (Model, tea.Cmd) {
	if m.focus == focusPreview {
		if len(m.panes) > 0 {
			m.setFocus(m.panes[len(m.panes)-1].id)
		}
		return m, nil
	}
	p := m.p()
	if p.spec.Kind == kindBoard {
		p.moveBoardCol(-1)
		return m.afterMove()
	}
	return m, nil
}

func (m Model) keyL() (Model, tea.Cmd) {
	p := m.focusedView()
	if p != nil && p.spec.Kind == kindBoard && m.focus == p.id {
		p.moveBoardCol(1)
		return m.afterMove()
	}
	if m.previewOn {
		m.setFocus(focusPreview)
	}
	return m, nil
}

func (m Model) afterMove() (Model, tea.Cmd) {
	var c tea.Cmd
	m, c = m.previewCmd()
	cmds := []tea.Cmd{c}
	if p := m.focusedView(); p != nil {
		var bound tea.Cmd
		m, bound = m.refreshBound(p.id)
		cmds = append(cmds, bound)
	}
	return m, batchCmds(cmds)
}

func (m Model) startSearch() (Model, tea.Cmd) {
	m.pending = ""
	if m.screen == kindNote {
		var cmd tea.Cmd
		m, cmd = m.historyGo(-1)
		m.overlay = overlaySearch
		return m, cmd
	}
	m.overlay = overlaySearch
	return m, nil
}

func (m Model) keysNote(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := keyIdent(msg)
	if m.pending == "g" {
		m.pending = ""
		if key == "g" {
			m.noteScroll = 0
			return m, nil
		}
		if key == "h" {
			return m.goHome()
		}
	}
	if m.pending == "[" {
		m.pending = ""
		if key == "d" {
			return m.openDailyShift(-1)
		}
		return m.historyGo(-1)
	}
	if m.pending == "]" {
		m.pending = ""
		if key == "d" {
			return m.openDailyShift(1)
		}
		return m.historyGo(1)
	}
	if isSlash(msg) {
		return m.startSearch()
	}
	if isSpace(msg) {
		return m.startLeader()
	}
	switch key {
	case ",":
		return m.openConfigAtView()
	case "s":
		return m.startSet()
	case "esc":
		if m.pane == paneBacklinks {
			m.pane = paneMain
			return m, nil
		}
		return m.historyGo(-1)
	case "backspace", "ctrl+o":
		return m.historyGo(-1)
	case "ctrl+i":
		return m.historyGo(1)
	case "ctrl+p":
		return m.openNotesPicker()
	case "r":
		if m.note != nil {
			gen := m.nextGen()
			m.loading = true
			return m, fetchRead(m.client, gen, m.note.ObjectID, "note")
		}
		return m, nil
	case "tab":
		m.cycleLink(1)
		return m, nil
	case "shift+tab":
		m.cycleLink(-1)
		return m, nil
	case "h", "left":
		m.pane = paneMain
		return m, nil
	case "l", "right":
		m.pane = paneBacklinks
		return m, nil
	case "[":
		if isDailyNoteID(m.noteID()) {
			m.pending = "["
			return m, nil
		}
		return m.historyGo(-1)
	case "]":
		if isDailyNoteID(m.noteID()) {
			m.pending = "]"
			return m, nil
		}
		return m.historyGo(1)
	case "enter":
		return m.followOrOpenBacklink()
	case "j", "down":
		if m.pane == paneBacklinks {
			return m.keysNoteMoveBack(1)
		}
		m.noteScroll++
		return m, nil
	case "k", "up":
		if m.pane == paneBacklinks {
			return m.keysNoteMoveBack(-1)
		}
		if m.noteScroll > 0 {
			m.noteScroll--
		}
		return m, nil
	case "g":
		m.pending = "g"
		return m, nil
	case "G":
		m.noteScroll = 1 << 20
		return m, nil
	case "ctrl+d":
		m.noteScroll += m.pageSize()
		return m, nil
	case "ctrl+u":
		m.noteScroll = max(0, m.noteScroll-m.pageSize())
		return m, nil
	}
	return m, nil
}

func (m Model) cycleGroup() (Model, tea.Cmd) {
	p := m.p()
	if p.spec.Kind != layout.KindDate {
		m.status = p.spec.DisplayName()
		return m, nil
	}
	next := layout.NextGranularity(p.spec)
	p.applySpec(next, m.typeSchemaFor(p))
	m.status = next.DisplayName() + " / " + next.Granularity
	return m.previewCmd()
}

func (m Model) togglePreview() (Model, tea.Cmd) {
	m.previewOn = !m.previewOn
	if p := m.focusedView(); p != nil {
		p.previewOff = !m.previewOn
	}
	if !m.previewOn {
		if m.focus == focusPreview {
			m.focusMainArea()
		}
		return m, nil
	}
	return m.previewCmd()
}

func (m Model) maybeTraitPreview(p *viewState) (Model, tea.Cmd) {
	if p == nil {
		return m.previewCmd()
	}
	trait := p.queryKind == "trait" || traitRows(p.objects)
	if trait && !p.previewOff {
		m.previewOn = true
	}
	return m.previewCmd()
}

func (m Model) previewCmd() (Model, tea.Cmd) {
	if !m.previewOn || m.screen == kindNote || m.screen == kindHome {
		return m, nil
	}
	obj := m.selectedObject()
	if obj == nil {
		m.preview = nil
		m.previewID = ""
		m.previewLine = 0
		m.previewBody = ""
		return m, nil
	}
	ref := obj.OpenRef()
	if ref == "" {
		m.preview = nil
		m.previewID = ""
		m.previewLine = 0
		m.previewBody = ""
		return m, nil
	}
	same := m.previewID == ref && m.preview != nil
	m.previewLine = obj.Line
	m.scrollNeedle = objectNeedle(*obj)
	if same {
		m.applyPreviewScroll()
		return m, nil
	}
	m.previewID = ref
	if rd, ok := m.readCache[ref]; ok {
		m.setPreview(rd)
		return m, nil
	}
	m.previewLoading = true
	return m, fetchRead(m.client, m.gen, ref, "preview")
}

func (m *Model) move(delta int) {
	if p := m.focusedView(); p != nil {
		p.move(delta)
	}
}

func (m *Model) moveToStart() {
	if m.focus == focusPreview {
		m.previewScroll = 0
		return
	}
	if p := m.focusedView(); p != nil {
		p.moveToStart()
	}
}

func (m *Model) moveToEnd() {
	if p := m.focusedView(); p != nil {
		p.moveToEnd()
	}
}

func (m *Model) moveBack(delta int) {
	if m.note == nil {
		return
	}
	m.backIdx = clamp(m.backIdx+delta, 0, max(0, len(m.note.Backlinks)-1))
}

func (m Model) keysNoteMoveBack(delta int) (Model, tea.Cmd) {
	m.moveBack(delta)
	return m, m.backlinkPreviewCmd()
}

func (m Model) backlinkPreviewCmd() tea.Cmd {
	if m.note == nil || m.backIdx < 0 || m.backIdx >= len(m.note.Backlinks) {
		return nil
	}
	src := strings.TrimSpace(m.note.Backlinks[m.backIdx].Source)
	if src == "" {
		return nil
	}
	if _, ok := m.readCache[src]; ok {
		return nil
	}
	return fetchRead(m.client, m.gen, src, "backlink")
}

func (m *Model) cycleLink(delta int) {
	if m.note == nil || len(m.note.Links) == 0 {
		return
	}
	n := len(m.note.Links)
	m.linkIdx = (m.linkIdx + delta + n) % n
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

func (m Model) openSelectedNote() (Model, tea.Cmd) {
	obj := m.selectedObject()
	if obj == nil {
		return m, nil
	}
	id := obj.OpenRef()
	if id == "" {
		return m, nil
	}
	m.scrollNeedle = objectNeedle(*obj)
	return m.openNoteAt(id, obj.Line)
}

func (m Model) openNote(id string) (Model, tea.Cmd) {
	return m.openNoteAt(id, 0)
}

func (m Model) openNoteAt(id string, line int) (Model, tea.Cmd) {
	if id == "" {
		return m, nil
	}
	if m.screen == kindNote && m.histPtr >= 0 && m.histPtr < len(m.hist) && m.hist[m.histPtr].NoteID == id {
		if line > 0 {
			m.setCurrentNoteLine(line)
			return m.fetchNote(id)
		}
		return m, nil
	}
	m.beginNav()
	m.overlay = overlayNone
	fr := histFrame{Screen: kindNote, NoteID: id, Line: line}
	if m.histPtr < 0 || len(m.hist) == 0 {
		m.hist = []histFrame{fr}
		m.histPtr = 0
	} else {
		m.hist = append(m.hist, fr)
		m.histPtr = len(m.hist) - 1
	}
	return m.fetchNote(id)
}

func (m Model) fetchNote(id string) (Model, tea.Cmd) {
	gen := m.nextGen()
	m.loading = true
	m.status = "reading " + id + "…"
	m.overlay = overlayNone
	return m, fetchRead(m.client, gen, id, "note")
}

func (m *Model) restoreNoteFrame(rd *api.ReadResult) bool {
	if m.histPtr < 0 || m.histPtr >= len(m.hist) {
		return false
	}
	fr := m.hist[m.histPtr]
	if fr.Screen != kindNote || !fr.HasView {
		return false
	}
	nLinks, nBack := 0, 0
	if rd != nil {
		nLinks = len(rd.Links)
		nBack = len(rd.Backlinks)
	}
	m.noteScroll = max(0, fr.Scroll)
	m.pane = fr.Pane
	if m.pane == paneBacklinks && nBack == 0 {
		m.pane = paneMain
	}
	m.linkIdx = clamp(fr.LinkIdx, 0, max(0, nLinks-1))
	m.backIdx = clamp(fr.BackIdx, 0, max(0, nBack-1))
	return true
}

func (m Model) followOrOpenBacklink() (Model, tea.Cmd) {
	if m.note == nil {
		return m, nil
	}
	if m.pane == paneBacklinks {
		if m.backIdx >= 0 && m.backIdx < len(m.note.Backlinks) {
			g := m.note.Backlinks[m.backIdx]
			content := ""
			if rd, ok := m.readCache[g.Source]; ok && rd != nil {
				content = rd.Content
			}
			m.scrollNeedle = firstNonEmpty(backlinkNeedles(g, m.note.ObjectID)...)
			return m.openNoteAt(g.Source, backlinkAnchorLine(g, content, m.note.ObjectID))
		}
		return m, nil
	}
	if len(m.note.Links) == 0 {
		return m, nil
	}
	link := m.note.Links[m.linkIdx]
	if tgt := link.FollowTarget(); tgt != "" {
		return m.openNote(tgt)
	}
	if link.Status == api.LinkAmbiguous {
		m.errMsg = "ambiguous: " + strings.Join(link.Matches, ", ")
		return m, nil
	}
	m.errMsg = "unresolved: " + link.Target
	return m, nil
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

func (m Model) noteBodyWidth() int {
	w := m.width - 4
	if m.note != nil && len(m.note.Backlinks) > 0 {
		w -= 22
	}
	if w < 24 {
		w = 24
	}
	return w
}

func (m Model) noteID() string {
	if m.note == nil {
		return ""
	}
	return m.note.ObjectID
}
