package ui

import (
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	defaultPollInterval = config.DefaultPollInterval
	refreshDebounce     = config.DefaultRefreshDebounce
	maxPollBackoff      = config.DefaultMaxPollBackoff
	pollTimeout         = config.DefaultPollTimeout
	liveErrPoll         = "poll err"
	liveErrRefresh      = "refresh err"
)

func (m Model) pollCmd() tea.Cmd {
	d := m.pollDelay()
	if d <= 0 || m.client == nil {
		return nil
	}
	return tea.Tick(d, func(time.Time) tea.Msg {
		return pollTickMsg{}
	})
}

func (m Model) pollDelay() time.Duration {
	if m.pollInterval <= 0 {
		return 0
	}
	capAt := m.maxPollBackoff
	if capAt <= 0 {
		capAt = maxPollBackoff
	}
	d := m.pollInterval
	for i := 0; i < m.pollFails && d < capAt; i++ {
		if d > capAt/2 {
			d = capAt
			break
		}
		d *= 2
	}
	if d > capAt {
		d = capAt
	}
	return d
}

func (m Model) debounceCmd(seq int) tea.Cmd {
	d := m.refreshDebounce
	if d <= 0 {
		d = refreshDebounce
	}
	return tea.Tick(d, func(time.Time) tea.Msg {
		return debounceMsg{seq: seq}
	})
}

func (m Model) onPollTick() (Model, tea.Cmd) {
	if m.client == nil {
		return m, nil
	}
	return m, fetchRevision(m.client, m.pollTimeout)
}

func (m Model) onRevision(msg revisionMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		m.pollFails++
		m.liveErr = liveErrPoll
		return m, m.pollCmd()
	}
	m.pollFails = 0
	m.liveErr = ""
	if msg.rev == nil || msg.rev.Generation == "" {
		m.pollFails++
		m.liveErr = liveErrPoll
		return m, m.pollCmd()
	}
	if m.revGeneration == "" {
		m.revGeneration = msg.rev.Generation
		m.revCounter = msg.rev.Counter
		return m, m.pollCmd()
	}
	if msg.rev.Generation != m.revGeneration {
		m.refreshSeq++
		m.revGeneration = msg.rev.Generation
		m.revCounter = msg.rev.Counter
		m.dropCaches()
		return m, batchCmds([]tea.Cmd{fetchStartup(m.client, true), m.pollCmd()})
	}
	if msg.rev.Counter != m.revCounter {
		m.revCounter = msg.rev.Counter
		m.refreshSeq++
		seq := m.refreshSeq
		return m, batchCmds([]tea.Cmd{m.debounceCmd(seq), m.pollCmd()})
	}
	return m, m.pollCmd()
}

func (m Model) onDebounce(msg debounceMsg) (Model, tea.Cmd) {
	if msg.seq != m.refreshSeq {
		return m, nil
	}
	return m.liveRefetch(true)
}

func (m *Model) dropCaches() {
	m.client = m.client.WithIndexSession()
	m.dropQueryCache()
	m.readCache = map[string]*api.ReadResult{}
	m.noteIndex = map[string]api.Object{}
	m.overlays = nil
	m.corpusDone = false
	m.needPrefetch = true
	m.corpusLoading = false
}

func (m *Model) dropQueryCache() {
	m.queryCache = map[string]queryCacheEntry{}
}

func (m *Model) applyRevision(rev *api.Revision) {
	if rev == nil {
		return
	}
	m.revGeneration = rev.Generation
	m.revCounter = rev.Counter
}

func (m *Model) rebindPanesFromSchema() {
	for _, p := range m.panes {
		if p == nil {
			continue
		}
		if p.viewName != "" && m.cfg != nil {
			v, ok := m.cfg.Views[p.viewName]
			if !ok {
				continue
			}
			applyViewSource(p, m.schema, v)
			p.applySpec(v.Spec(p.viewName), m.typeSchemaFor(p))
			continue
		}
		if p.typeName != "" {
			if ts, ok := m.schema.Types[p.typeName]; ok {
				p.applySpec(p.spec, ts)
			}
		}
	}
}

type liveChrome struct {
	focus         string
	lastMainFocus string
	screen        string
	pane          pane
	zoomed        bool
}

func (m Model) snapshotLiveChrome() liveChrome {
	return liveChrome{
		focus:         m.focus,
		lastMainFocus: m.lastMainFocus,
		screen:        m.screen,
		pane:          m.pane,
		zoomed:        m.zoomed,
	}
}

func (m *Model) restoreLiveChrome(s liveChrome) {
	m.zoomed = s.zoomed
	m.lastMainFocus = s.lastMainFocus
	m.focus = s.focus
	m.pane = s.pane
	m.screen = s.screen
}

func (m Model) liveRefetch(keep bool) (Model, tea.Cmd) {
	snap := m.snapshotLiveChrome()
	var cmds []tea.Cmd
	if m.previewOn && m.previewID != "" {
		if m.readCache != nil {
			delete(m.readCache, m.previewID)
		}
		m.previewLoading = true
		cmds = append(cmds, fetchReadFull(m.client, m.gen, m.previewID, "preview", keep, true))
	}
	m.dropQueryCache()
	for _, p := range m.panes {
		if p == nil {
			continue
		}
		if p.bind != "" {
			continue
		}
		var cmd tea.Cmd
		m, cmd = m.queryPane(p, "", keep, true)
		cmds = append(cmds, cmd)
	}
	// Pane queries advance m.gen. Allocate the note generation last so
	// onRead accepts this result even with a view behind the note.
	if m.screen == kindNote && m.note != nil && m.note.ObjectID != "" {
		id := m.note.ObjectID
		delete(m.readCache, id)
		gen := m.nextGen()
		cmds = append(cmds, fetchReadFull(m.client, gen, id, "note", keep, true))
	}
	m.restoreLiveChrome(snap)
	return m, batchCmds(cmds)
}

func (m *Model) restorePaneCursor(p *viewState) {
	if p == nil || !p.keepCursor {
		return
	}
	if p.restoreID == "" || !p.selectID(p.restoreID) {
		if p.restoreID != "" {
			p.clampCursor()
		}
	} else {
		p.listOff = p.restoreOff
	}
	p.keepCursor = false
	p.restoreID = ""
}

func (m Model) reloadFromSchema(msg schemaMsg) (Model, tea.Cmd) {
	snap := m.snapshotLiveChrome()
	if msg.schema != nil {
		m.schema = *msg.schema
	}
	if msg.commands != nil {
		m.commands = msg.commands
	}
	m.applyRevision(msg.revision)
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
	}
	m.rebindPanesFromSchema()
	if name := m.pendingOpenType; name != "" {
		m.pendingOpenType = ""
		m.restoreLiveChrome(snap)
		return m.loadType(name)
	}
	if name := m.pendingOpenView; name != "" {
		m.pendingOpenView = ""
		m.restoreLiveChrome(snap)
		if m.cfg != nil {
			if _, ok := m.cfg.Views[name]; ok {
				return m.loadNamedView(name)
			}
		}
	}
	m, cmd := m.liveRefetch(false)
	m.restoreLiveChrome(snap)
	if m.needPrefetch {
		// The first result after an index rebuild will also request stats.
		if len(m.panes) == 0 {
			var corpus tea.Cmd
			m, corpus = m.ensureCorpus()
			cmd = batchCmds([]tea.Cmd{cmd, corpus})
		}
		return m, cmd
	}
	return m, batchCmds([]tea.Cmd{cmd, fetchVaultStats(m.client)})
}
