package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

type schemaMsg struct {
	schema   *api.Schema
	queries  []api.SavedQuery
	session  *api.Session
	revision *api.Revision
	commands *api.Commands
	reload   bool
	err      error
}

type revisionMsg struct {
	rev *api.Revision
	err error
}

type pollTickMsg struct{}

type debounceMsg struct {
	seq int
}

type queryMsg struct {
	gen        int
	pane       string
	objects    []api.Object
	typeName   string
	queryKind  string
	hasMore    bool
	total      int
	offset     int
	nextOffset int
	vault      string
	err        error
}

type objectsMsg struct {
	objects    []api.Object
	offset     int
	nextOffset int
	hasMore    bool
	total      int
	fallback   bool
	err        error
}

type readMsg struct {
	gen     int
	purpose string // note | preview
	id      string
	result  *api.ReadResult
	vault   string
	keep    bool
	live    bool
	err     error
}

type searchMsg struct {
	gen    int
	query  string
	result *api.SearchResult
	err    error
}

type dateMsg struct {
	gen    int
	date   string
	result *api.DateResult
	err    error
}

type vaultStatsMsg struct {
	stats *api.VaultStats
	err   error
}

type prefetchMsg struct {
	objects []api.Object
	rest    []string
}

type editorDoneMsg struct {
	err      error
	objectID string
	config   bool
}

func fetchSchema(c *api.Client) tea.Cmd {
	return fetchStartup(c, false)
}

func fetchStartup(c *api.Client, reload bool) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("schema", time.Now())
		if c == nil {
			return schemaMsg{reload: reload, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		sess, _ := c.Session(ctx)
		rev, rerr := c.Revision(ctx)
		if rerr != nil {
			return schemaMsg{session: sess, reload: reload, err: revisionRequiredErr(rerr)}
		}
		sch, err := c.Schema(ctx)
		if err != nil {
			return schemaMsg{session: sess, revision: rev, reload: reload, err: err}
		}
		qs, qerr := c.SavedQueries(ctx)
		if qerr == nil && len(qs) > 0 {
			if sch.Queries == nil {
				sch.Queries = map[string]api.SavedQuery{}
			}
			for _, q := range qs {
				if strings.TrimSpace(q.Name) == "" {
					continue
				}
				sch.Queries[q.Name] = q
			}
		}
		cmds, _ := c.Commands(ctx)
		return schemaMsg{schema: sch, queries: qs, session: sess, revision: rev, commands: cmds, reload: reload}
	}
}

func fetchVaultStats(c *api.Client) tea.Cmd {
	if c == nil {
		return nil
	}
	return func() tea.Msg {
		defer finishSlow("vault_stats", time.Now())
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		st, err := c.VaultStats(ctx)
		if err != nil {
			return vaultStatsMsg{err: err}
		}
		return vaultStatsMsg{stats: st}
	}
}

func fetchRevision(c *api.Client, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("revision", time.Now())
		if c == nil {
			return revisionMsg{err: errNoClient}
		}
		if timeout <= 0 {
			timeout = pollTimeout
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		rev, err := c.Revision(ctx)
		if err != nil {
			return revisionMsg{err: err}
		}
		return revisionMsg{rev: rev}
	}
}

func fetchQuery(c *api.Client, pane string, gen int, query, typeName string, limit, offset int, ts api.TypeSchema, inputs map[string]string, project map[string]api.Projection) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("query", time.Now())
		if c == nil {
			return queryMsg{gen: gen, pane: pane, offset: offset, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		qr, meta, err := c.QueryInputs(ctx, query, limit, offset, inputs, project)
		if err != nil {
			return queryMsg{gen: gen, pane: pane, offset: offset, err: err}
		}
		if typeName == "" {
			typeName = qr.Type
		}
		vault := ""
		if meta != nil && meta.VaultContext != nil {
			vault = meta.VaultContext.Path
		}
		objs := api.ObjectsFromQuery(qr, ts)
		off := qr.Offset
		if offset > 0 && off == 0 {
			off = offset
		}
		next := 0
		if qr.NextOffset != nil {
			next = *qr.NextOffset
		} else if qr.HasMore {
			next = off + len(objs)
		}
		return queryMsg{
			gen:        gen,
			pane:       pane,
			objects:    objs,
			typeName:   typeName,
			queryKind:  qr.QueryKind,
			hasMore:    qr.HasMore,
			total:      qr.Total,
			offset:     off,
			nextOffset: next,
			vault:      vault,
		}
	}
}

func fetchRead(c *api.Client, gen int, ref, purpose string) tea.Cmd {
	return fetchReadFull(c, gen, ref, purpose, false, false)
}

func fetchReadFull(c *api.Client, gen int, ref, purpose string, keep, live bool) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("read", time.Now())
		if c == nil {
			return readMsg{gen: gen, purpose: purpose, id: ref, keep: keep, live: live, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rd, meta, err := c.Read(ctx, ref)
		if err != nil {
			return readMsg{gen: gen, purpose: purpose, id: ref, keep: keep, live: live, err: err}
		}
		vault := ""
		if meta != nil && meta.VaultContext != nil {
			vault = meta.VaultContext.Path
		}
		return readMsg{gen: gen, purpose: purpose, id: ref, result: rd, vault: vault, keep: keep, live: live}
	}
}

func fetchDate(c *api.Client, gen int, date string) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("date", time.Now())
		if c == nil {
			return dateMsg{gen: gen, date: date, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		dr, err := c.Date(ctx, date)
		if err != nil {
			return dateMsg{gen: gen, date: date, err: err}
		}
		return dateMsg{gen: gen, date: date, result: dr}
	}
}

func fetchSearch(c *api.Client, gen int, q string) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("search", time.Now())
		if c == nil {
			return searchMsg{gen: gen, query: q, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		sr, err := c.Search(ctx, q, 20)
		if err != nil {
			return searchMsg{gen: gen, query: q, err: err}
		}
		return searchMsg{gen: gen, query: q, result: sr}
	}
}

const objectsPageSize = 200

func fetchObjectsPage(c *api.Client, offset, limit int) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("objects", time.Now())
		if c == nil {
			return objectsMsg{fallback: true, err: errNoClient}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.Objects(ctx, limit, offset)
		if err != nil {
			return objectsMsg{
				err:      err,
				fallback: api.IsCommandNotAllowed(err) || api.IsNotFound(err),
				offset:   offset,
			}
		}
		next := offset + len(res.Items)
		if res.NextOffset != nil {
			next = *res.NextOffset
		}
		return objectsMsg{
			objects:    api.ObjectsFromCorpus(res.Items),
			offset:     res.Offset,
			nextOffset: next,
			hasMore:    res.HasMore,
			total:      res.Total,
		}
	}
}

func fetchPrefetch(c *api.Client, typeName string, rest []string, limit int, ts api.TypeSchema) tea.Cmd {
	return func() tea.Msg {
		defer finishSlow("prefetch", time.Now())
		if c == nil || typeName == "" {
			return prefetchMsg{rest: rest}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		qr, _, err := c.Query(ctx, "type:"+typeName, limit)
		if err != nil {
			return prefetchMsg{rest: rest}
		}
		return prefetchMsg{objects: api.ObjectsFromQuery(qr, ts), rest: rest}
	}
}

type staticErr string

func (e staticErr) Error() string { return string(e) }

const errNoClient staticErr = "no raven api client"

func revisionRequiredErr(err error) error {
	if err == nil || errors.Is(err, api.ErrNoRevision) {
		return errRevisionRequired
	}
	return fmt.Errorf("%s: %w", api.RevisionRequired, err)
}

const errRevisionRequired staticErr = api.RevisionRequired
