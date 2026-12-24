package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ErrNoSession means this rvn api has no GET /v1/session (pre-PR 306).
var ErrNoSession = errors.New("rvn api has no GET /v1/session")

// ErrNoRevision means this rvn api does not report an index revision
// (pre-PR 312: no GET /v1/revision, or empty generation).
var ErrNoRevision = errors.New("rvn api has no GET /v1/revision")

// RevisionRequired is the hard-break message when the attached rvn api
// cannot report {generation, counter}.
const RevisionRequired = "this rvn api does not report an index revision. Perch requires GET /v1/revision to return {generation, counter}. Upgrade Raven."

// StatusError is an HTTP failure from rvn api (including non-JSON 404s).
type StatusError struct {
	Status int
	Path   string
	Body   string
}

func (e *StatusError) Error() string {
	if e == nil {
		return "raven api error"
	}
	if e.Body != "" {
		return fmt.Sprintf("raven api %s: HTTP %d: %s", e.Path, e.Status, truncate(e.Body, 200))
	}
	return fmt.Sprintf("raven api %s: HTTP %d", e.Path, e.Status)
}

// IsCommandNotAllowed reports that this rvn api rejected the command (older allowlist).
func IsCommandNotAllowed(err error) bool {
	if err == nil {
		return false
	}
	var ei *ErrorInfo
	if errors.As(err, &ei) {
		return ei.Code == "COMMAND_NOT_ALLOWED"
	}
	return strings.Contains(err.Error(), "COMMAND_NOT_ALLOWED")
}

// IsNotFound reports a missing HTTP route (older rvn, or a typo).
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrNoSession) {
		return true
	}
	var se *StatusError
	if errors.As(err, &se) {
		return se.Status == http.StatusNotFound || se.Status == http.StatusMethodNotAllowed
	}
	return false
}

const (
	defaultTimeout = 15 * time.Second
	maxBody        = 8 << 20
	userAgent      = "perch/0.1.0"
)

// Client talks to rvn api over HTTP. It never imports Raven internals.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	UserAgent  string
	index      *indexSession
}

// An indexSession lets concurrent panes share the first Raven freshness
// check. After that, the API's vault watcher maintains the index.
type indexSession struct {
	mu    sync.Mutex
	ready bool
}

// WithIndexSession starts a new browsing session without changing the
// original client or any requests still running against the old index.
func (c *Client) WithIndexSession() *Client {
	if c == nil {
		return nil
	}
	next := *c
	next.index = &indexSession{}
	return &next
}

// invokeIndexed takes a new args map owned by the caller. Only the initial
// read runs under the lock. A failed request leaves the next read eligible
// to refresh, including the per-type fallback on servers without objects.
func (c *Client) invokeIndexed(ctx context.Context, command string, args map[string]any) (*Envelope, error) {
	s := c.index
	if s == nil {
		return c.Invoke(ctx, command, args)
	}
	s.mu.Lock()
	if s.ready {
		s.mu.Unlock()
		args["no-refresh"] = true
		return c.Invoke(ctx, command, args)
	}
	defer s.mu.Unlock()
	env, err := c.Invoke(ctx, command, args)
	s.ready = err == nil && env.OK
	return env, err
}

// NewClient returns a client for a loopback Raven API.
func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Token:      strings.TrimSpace(token),
		HTTPClient: loopbackHTTPClient(defaultTimeout),
		UserAgent:  userAgent,
	}
}

// Health GET /v1/health.
func (c *Client) Health(ctx context.Context) (*Health, error) {
	var h Health
	if err := c.getJSON(ctx, "/v1/health", &h); err != nil {
		return nil, err
	}
	return &h, nil
}

// Schema GET /v1/schema.
func (c *Client) Schema(ctx context.Context) (*Schema, error) {
	var s Schema
	if err := c.getJSON(ctx, "/v1/schema", &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Commands GET /v1/commands.
func (c *Client) Commands(ctx context.Context) (*Commands, error) {
	var out Commands
	if err := c.getJSON(ctx, "/v1/commands", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Session GET /v1/session. ErrNoSession if the route is missing (older rvn).
func (c *Client) Session(ctx context.Context) (*Session, error) {
	var s Session
	if err := c.getJSON(ctx, "/v1/session", &s); err != nil {
		if IsNotFound(err) {
			return nil, ErrNoSession
		}
		return nil, err
	}
	return &s, nil
}

// Revision GET /v1/revision. ErrNoRevision if the route is missing or the
// payload has no generation (older rvn, or an empty index identity).
func (c *Client) Revision(ctx context.Context) (*Revision, error) {
	var r Revision
	if err := c.getJSON(ctx, "/v1/revision", &r); err != nil {
		if IsNotFound(err) {
			return nil, ErrNoRevision
		}
		return nil, err
	}
	if strings.TrimSpace(r.Generation) == "" {
		return nil, ErrNoRevision
	}
	return &r, nil
}

// Invoke POST /v1/invoke. Command failures are HTTP 200 with ok:false.
func (c *Client) Invoke(ctx context.Context, command string, args map[string]any) (*Envelope, error) {
	command = strings.TrimSpace(command)
	if args == nil {
		args = map[string]any{}
	}
	body, err := json.Marshal(map[string]any{
		"command": command,
		"args":    args,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/v1/invoke", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	env, err := c.do(req)
	if err != nil {
		return nil, err
	}
	return env, nil
}

// Query runs the query command and returns a typed payload.
func (c *Client) Query(ctx context.Context, queryString string, limit int) (*QueryResult, *Meta, error) {
	return c.QueryInputs(ctx, queryString, limit, 0, nil, nil)
}

// QueryInputs is Query plus a saved-query `inputs` map bound to {{args.*}}.
// offset is sent as `offset` when > 0; page size is `limit`. project is sent as
// `project` when set and needs Raven 0.3.0.
func (c *Client) QueryInputs(ctx context.Context, queryString string, limit, offset int, inputs map[string]string, project map[string]Projection) (*QueryResult, *Meta, error) {
	args := map[string]any{"query_string": queryString}
	if limit > 0 {
		args["limit"] = limit
	}
	if offset > 0 {
		args["offset"] = offset
	}
	if len(inputs) > 0 {
		in := make(map[string]any, len(inputs))
		for k, v := range inputs {
			in[k] = v
		}
		args["inputs"] = in
	}
	if len(project) > 0 {
		args["project"] = project
	}
	env, err := c.invokeIndexed(ctx, "query", args)
	if err != nil {
		return nil, nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, env.Meta, err
	}
	var out QueryResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, env.Meta, fmt.Errorf("decode query: %w", err)
	}
	return &out, env.Meta, nil
}

// Objects lists the all-object corpus (index only). Older rvn returns COMMAND_NOT_ALLOWED.
func (c *Client) Objects(ctx context.Context, limit, offset int) (*ObjectsResult, error) {
	args := map[string]any{}
	if limit != 0 {
		args["limit"] = limit
	}
	if offset > 0 {
		args["offset"] = offset
	}
	env, err := c.invokeIndexed(ctx, "objects", args)
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	var out ObjectsResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, fmt.Errorf("decode objects: %w", err)
	}
	return &out, nil
}

// Read runs enriched read (includes data.links).
func (c *Client) Read(ctx context.Context, reference string) (*ReadResult, *Meta, error) {
	env, err := c.Invoke(ctx, "read", map[string]any{"reference": reference})
	if err != nil {
		return nil, nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, env.Meta, err
	}
	var out ReadResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, env.Meta, fmt.Errorf("decode read: %w", err)
	}
	return &out, env.Meta, nil
}

// Date runs the read-only date hub. dateArg is today/yesterday/tomorrow/YYYY-MM-DD;
// empty means today. This never creates a daily note.
func (c *Client) Date(ctx context.Context, dateArg string) (*DateResult, error) {
	args := map[string]any{}
	if strings.TrimSpace(dateArg) != "" {
		args["date"] = strings.TrimSpace(dateArg)
	}
	env, err := c.Invoke(ctx, "date", args)
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	var out DateResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, fmt.Errorf("decode date: %w", err)
	}
	return &out, nil
}

// Search runs full-text search.
func (c *Client) Search(ctx context.Context, query string, limit int) (*SearchResult, error) {
	args := map[string]any{"query": query}
	if limit > 0 {
		args["limit"] = limit
	}
	env, err := c.Invoke(ctx, "search", args)
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	var out SearchResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, fmt.Errorf("decode search: %w", err)
	}
	return &out, nil
}

// VaultStats runs the vault_stats command (index file/object/trait/ref counts).
func (c *Client) VaultStats(ctx context.Context) (*VaultStats, error) {
	env, err := c.invokeIndexed(ctx, "vault_stats", map[string]any{})
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	var out VaultStats
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, fmt.Errorf("decode vault_stats: %w", err)
	}
	return &out, nil
}

// Outlinks runs the outlinks command (wikilinks this object points at).
func (c *Client) Outlinks(ctx context.Context, reference string) (*OutlinksResult, error) {
	env, err := c.Invoke(ctx, "outlinks", map[string]any{"reference": reference})
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	var out OutlinksResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, fmt.Errorf("decode outlinks: %w", err)
	}
	return &out, nil
}

// Backlinks runs the backlinks command.
func (c *Client) Backlinks(ctx context.Context, reference string) ([]BacklinkGroup, error) {
	env, err := c.Invoke(ctx, "backlinks", map[string]any{"reference": reference})
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	groups, err := decodeBacklinks(env.Data)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// SavedQueries lists saved queries via query_saved_list.
func (c *Client) SavedQueries(ctx context.Context) ([]SavedQuery, error) {
	env, err := c.Invoke(ctx, "query_saved_list", nil)
	if err != nil {
		return nil, err
	}
	if err := envelopeErr(env); err != nil {
		return nil, err
	}
	var payload struct {
		Queries []SavedQuery `json:"queries"`
	}
	if err := json.Unmarshal(env.Data, &payload); err != nil {
		return nil, fmt.Errorf("decode saved queries: %w", err)
	}
	return payload.Queries, nil
}

func (c *Client) getJSON(ctx context.Context, path string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return err
	}
	env, err := c.do(req)
	if err != nil {
		return err
	}
	if err := envelopeErr(env); err != nil {
		return err
	}
	if dest == nil || len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Data, dest); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

func (c *Client) do(req *http.Request) (*Envelope, error) {
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	ua := c.UserAgent
	if ua == "" {
		ua = userAgent
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")

	ctx := req.Context()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
		req = req.WithContext(ctx)
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = loopbackHTTPClient(defaultTimeout)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxBody)
	}

	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, &StatusError{Status: resp.StatusCode, Path: req.URL.Path, Body: string(body)}
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed {
		return &env, &StatusError{Status: resp.StatusCode, Path: req.URL.Path, Body: string(body)}
	}
	if resp.StatusCode == http.StatusUnauthorized {
		if env.Error == nil {
			env.Error = &ErrorInfo{Code: "UNAUTHORIZED", Message: "missing or invalid bearer token"}
		}
		return &env, env.Error
	}
	if resp.StatusCode >= 400 && !env.OK {
		if env.Error != nil {
			return &env, env.Error
		}
		return &env, &StatusError{Status: resp.StatusCode, Path: req.URL.Path}
	}
	return &env, nil
}

// InvokeError is the command failure from an ok:false envelope.
func InvokeError(env *Envelope) error {
	return envelopeErr(env)
}

func envelopeErr(env *Envelope) error {
	if env == nil {
		return fmt.Errorf("empty raven envelope")
	}
	if env.OK {
		return nil
	}
	if env.Error != nil {
		return env.Error
	}
	return fmt.Errorf("raven command failed")
}

func decodeBacklinks(data json.RawMessage) ([]BacklinkGroup, error) {
	var asList []BacklinkGroup
	if err := json.Unmarshal(data, &asList); err == nil && len(asList) > 0 {
		return asList, nil
	}
	var payload struct {
		Items     []BacklinkGroup `json:"items"`
		Backlinks []BacklinkGroup `json:"backlinks"`
		Groups    []BacklinkGroup `json:"groups"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("decode backlinks: %w", err)
	}
	switch {
	case len(payload.Backlinks) > 0:
		return payload.Backlinks, nil
	case len(payload.Items) > 0:
		return payload.Items, nil
	case len(payload.Groups) > 0:
		return payload.Groups, nil
	}
	return asList, nil
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
