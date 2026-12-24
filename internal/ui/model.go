package ui

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/aidanlsb/perch/internal/frontmatter"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	previewMinW = 28

	kindList     = config.KindList
	kindBoard    = config.KindBoard
	kindDate     = config.KindDate
	kindCalendar = config.KindCalendar
	kindLinks    = config.KindLinks
	kindNote   = "note"
	kindBrowse = "browse"
	kindHome   = "home"
)

type pane int

const (
	paneMain pane = iota
	panePreview
	paneBacklinks
)

type overlay int

const (
	overlayNone overlay = iota
	overlaySearch
	overlayPicker
	overlayHelp
	overlayDate
	overlayRQL
	overlayArgs
	overlaySave
	overlayPrompt
	overlayConfirm
	overlayWhich
	overlayForm
)

type pickerKind int

const (
	pickerTypes pickerKind = iota
	pickerQueries
	pickerNotes
	pickerViews
	pickerSearch
	pickerNav
	pickerActions
	pickerTrash
	pickerFields
	pickerValues
	pickerRefs
	pickerTraits
)

type histFrame struct {
	Screen string

	NoteID  string
	Line    int
	Scroll  int
	Pane    pane
	LinkIdx int
	BackIdx int
	HasView bool

	Browse *browseSnap

	HomeSec int
	HomeCur [homeSectionCount]int
}

type browseSnap struct {
	currentView   string
	currentLayout string
	tree          layoutTree
	panes         []*viewState
	focus         string
	lastMainFocus string
	zoomed        bool
	previewOn     bool
	previewID     string
	previewLine   int
	previewScroll int
	searchQ       string
	searchHits    []int
	searchAt      int
}

type queryCacheEntry struct {
	objects    []api.Object
	typeName   string
	hasMore    bool
	total      int
	nextOffset int
}

// Options configure the TUI at start.
type Options struct {
	Client     *api.Client
	Config     *config.File
	ConfigPath string
	VaultPath  string
	Editor     string
	EditorMode string
	Open       string
	OpenInputs map[string]string
	// PollInterval is how often to GET /v1/revision. Zero uses [ui]
	// poll_interval (default 1s). Negative disables polling (tests).
	PollInterval time.Duration
	// ASCII forces an ASCII-only chrome (borders, cursors, brand).
	// Also set by PERCH_ASCII=1 or config `ascii = true`.
	ASCII bool
}

// Model is the Bubble Tea application state. Update is a pure-ish reducer
// so tests can drive it without a program.
type Model struct {
	client     *api.Client
	cfg        *config.File
	cfgPath    string
	vaultPath  string
	editor     string
	editorMode string
	queryLimit int

	width  int
	height int

	pane    pane
	overlay overlay
	which   whichGroup
	screen  string // home | browse | note
	pending string // g | ctrlw | [ | ] | space | (empty)

	schema     api.Schema
	commands   *api.Commands
	vaultStats *api.VaultStats

	tree          layoutTree
	panes         []*viewState
	focus         string
	lastMainFocus string
	zoomed        bool
	regs          []region
	currentView   string
	currentLayout string
	emptyPane     *viewState
	cfgWarnings   []string
	dateCur       string // YYYY-MM-DD in the daily picker
	datePurpose   string // daily | value | input
	datePick      datePicker
	helpOff       int

	searchQ    string
	searchHits []int
	searchAt   int

	note       *api.ReadResult
	noteDoc    frontmatter.Doc
	noteBody   string
	noteScroll int
	linkIdx    int
	backIdx    int
	hist       []histFrame
	histPtr    int

	homeSec int
	homeCur [homeSectionCount]int

	fromNav     bool
	fromQueries bool
	navReplace  bool

	previewOn      bool
	previewID      string
	previewLine    int
	preview        *api.ReadResult
	previewDoc     frontmatter.Doc
	previewBody    string
	previewScroll  int
	previewWidth   int
	previewLoading bool

	pickerKind pickerKind
	pickerQ    string
	pickerAll  []pickItem
	pickerHit  []pickItem
	pickerCur  int
	rql        string
	saveName   string

	argsQuery *api.SavedQuery
	argsNames []string
	argsIdx   int
	argsVals  map[string]string
	argsBuf   string

	daily     *api.DailyInfo
	vaultName string
	session   *api.Session

	queryCache map[string]queryCacheEntry
	readCache  map[string]*api.ReadResult
	noteIndex  map[string]api.Object

	needPrefetch  bool
	corpusDone    bool
	corpusLoading bool

	status      string
	errMsg      string
	liveErr     string
	loading     bool
	ascii       bool
	spinFrame   int
	chromeArmed bool
	toastText   string
	toastKind   string
	toastLeft   int
	gen         int
	ready       bool
	open        string
	openInputs  map[string]string

	pollInterval    time.Duration
	refreshDebounce time.Duration
	maxPollBackoff  time.Duration
	pollTimeout     time.Duration
	revGeneration   string
	revCounter      int64
	pollFails       int
	refreshSeq      int

	mut             mutState
	pendingOpenType string
	pendingOpenView string

	overlays       []objectOverlay
	scrollNeedle   string
	pendingCreated string
	pendingStatus  string

	form    createForm
	created createdToast

	lastTrash []string
}

type objectOverlay struct {
	id      string
	fields  map[string]any
	unset   []string
	created *api.Object
}

// NewModel constructs an empty UI. Call Init to fetch the schema.
func NewModel(opts Options) Model {
	cfg := opts.Config
	if cfg == nil {
		cfg = &config.File{}
	}
	var poll time.Duration
	switch {
	case opts.PollInterval < 0:
		poll = 0
	case opts.PollInterval > 0:
		poll = opts.PollInterval
	default:
		poll = cfg.UI.Poll()
	}
	applyTheme(cfg.UI)
	cfgASCII := false
	if cfg != nil {
		cfgASCII = cfg.ASCII
	}
	return Model{
		client:          opts.Client.WithIndexSession(),
		cfg:             cfg,
		cfgPath:         opts.ConfigPath,
		vaultPath:       opts.VaultPath,
		editor:          opts.Editor,
		editorMode:      opts.EditorMode,
		queryLimit:      cfg.QueryLimit(config.Present{}),
		screen:          kindBrowse,
		pane:            paneMain,
		histPtr:         -1,
		queryCache:      map[string]queryCacheEntry{},
		readCache:       map[string]*api.ReadResult{},
		noteIndex:       map[string]api.Object{},
		open:            strings.TrimSpace(opts.Open),
		openInputs:      copyStringMap(opts.OpenInputs),
		pollInterval:    poll,
		refreshDebounce: cfg.UI.Debounce(),
		maxPollBackoff:  cfg.UI.Backoff(),
		pollTimeout:     cfg.UI.Timeout(),
		ascii:           resolveASCII(opts.ASCII, cfgASCII),
	}
}

func (m Model) Init() tea.Cmd {
	return fetchSchema(m.client)
}

func (m *Model) nextGen() int {
	m.gen++
	return m.gen
}

func (m *Model) applyFilterAndGroup() {
	p := m.p()
	if p == nil {
		return
	}
	p.applyFilterAndGroupQ(m.typeSchemaFor(p), m.searchQ)
	m.recomputeSearchHits()
}

func (m *Model) applyPaneFilter(p *viewState) {
	if p == nil {
		return
	}
	q := ""
	if m.p() == p {
		q = m.searchQ
	}
	p.applyFilterAndGroupQ(m.typeSchemaFor(p), q)
}

func cacheKey(query string, inputs map[string]string, project map[string]api.Projection) string {
	if len(project) > 0 {
		b, _ := json.Marshal(project)
		query += " " + string(b)
	}
	if len(inputs) == 0 {
		return query
	}
	keys := make([]string, 0, len(inputs))
	for k := range inputs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(query)
	for _, k := range keys {
		b.WriteByte(' ')
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(inputs[k])
	}
	return b.String()
}

func (m Model) pageSize() int {
	h := m.height - 4
	if h < 8 {
		h = 8
	}
	return max(1, h/2)
}

func (m Model) currentLayoutName() string {
	p := m.p()
	if p.viewName != "" {
		return p.viewName
	}
	return p.spec.DisplayName()
}

func defaultFields(ts api.TypeSchema) []string {
	names := ts.FieldNames()
	if len(names) > 4 {
		return names[:4]
	}
	return names
}

func dropLastRune(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return ""
	}
	return string(r[:len(r)-1])
}

func (m *Model) mergeNotes(objs []api.Object) {
	if m.noteIndex == nil {
		m.noteIndex = map[string]api.Object{}
	}
	for _, o := range objs {
		if !o.IsFileObject() {
			continue
		}
		m.noteIndex[o.ID] = o
	}
}

func (m *Model) resolveTraitTitles(objects []api.Object) {
	for i := range objects {
		objects[i].Title = m.displayTitle(objects[i])
	}
}

func (m *Model) refreshTraitTitles() {
	for _, p := range m.panes {
		if p == nil || !traitRows(p.objects) {
			continue
		}
		m.resolveTraitTitles(p.objects)
		m.applyPaneFilter(p)
	}
}
