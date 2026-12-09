package config

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	AfterRefresh = "refresh"
	AfterExit    = "exit"
	AfterNone    = "none"

	IssueWarning = "warning"
)

// Action is one [[views.<name>.actions]] entry: a hotkey that invokes an
// rvn api command, opens a view / ad-hoc query, or opens the create form.
// Exactly one of Invoke, Open, or Create is required.
type Action struct {
	Key     string         `toml:"key" json:"key"`
	Label   string         `toml:"label" json:"label"`
	Invoke  string         `toml:"invoke,omitempty" json:"invoke,omitempty"`
	Args    map[string]any `toml:"args,omitempty" json:"args,omitempty"`
	Inputs  []ActionInput  `toml:"inputs,omitempty" json:"inputs,omitempty"`
	Confirm bool           `toml:"confirm,omitempty" json:"confirm,omitempty"`
	After   string         `toml:"after,omitempty" json:"after,omitempty"`
	Open    *ActionOpen    `toml:"open,omitempty" json:"open,omitempty"`
	Create  *ActionCreate  `toml:"create,omitempty" json:"create,omitempty"`
}

// ActionOpen is the open = { query | view } target of an action.
type ActionOpen struct {
	Query string `toml:"query,omitempty" json:"query,omitempty"`
	View  string `toml:"view,omitempty" json:"view,omitempty"`
}

// Row is the template context for one cursor or selected object.
type Row struct {
	ID     string
	Path   string
	Line   int
	Type   string
	Value  string
	Fields map[string]any
	Inputs map[string]string
}

func (a Action) IsInvoke() bool {
	return strings.TrimSpace(a.Invoke) != ""
}

func (a Action) IsOpen() bool {
	if a.Open == nil {
		return false
	}
	return strings.TrimSpace(a.Open.Query) != "" || strings.TrimSpace(a.Open.View) != ""
}

func (a Action) OpenQuery() string {
	if a.Open == nil {
		return ""
	}
	return strings.TrimSpace(a.Open.Query)
}

func (a Action) OpenView() string {
	if a.Open == nil {
		return ""
	}
	return strings.TrimSpace(a.Open.View)
}

func (a Action) AfterMode() string {
	s := strings.ToLower(strings.TrimSpace(a.After))
	if s == "" {
		return AfterRefresh
	}
	return s
}

func (a Action) ArgStrings() map[string]string {
	if len(a.Args) == 0 {
		return nil
	}
	out := make(map[string]string, len(a.Args))
	for k, v := range a.Args {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		out[k] = argString(v)
	}
	return out
}

func argString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case json.Number:
		return t.String()
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(b)
	}
}

func (v *View) normalizeActions() error {
	acts, issues := normalizeActions(v.Actions)
	for _, is := range issues {
		if is.Level != IssueWarning {
			return fmt.Errorf("%s", is.Message)
		}
	}
	v.Actions = acts
	return nil
}

func normalizeActions(in []Action) ([]Action, []Issue) {
	if len(in) == 0 {
		return nil, nil
	}
	out := make([]Action, 0, len(in))
	var issues []Issue
	seen := map[string]int{}
	for i, raw := range in {
		a, errs := normalizeAction(raw, i)
		issues = append(issues, errs...)
		hasErr := false
		for _, e := range errs {
			if e.Level != IssueWarning {
				hasErr = true
				break
			}
		}
		if hasErr {
			continue
		}
		if prev, ok := seen[a.Key]; ok {
			issues = append(issues, Issue{
				Message: fmt.Sprintf("actions[%d]: duplicate key %q (also actions[%d])", i, a.Key, prev),
			})
			continue
		}
		seen[a.Key] = i
		out = append(out, a)
	}
	return out, issues
}

func normalizeAction(a Action, i int) (Action, []Issue) {
	var issues []Issue
	prefix := fmt.Sprintf("actions[%d]", i)
	a.Key = strings.TrimSpace(a.Key)
	a.Label = strings.TrimSpace(a.Label)
	a.Invoke = strings.TrimSpace(a.Invoke)
	a.After = strings.ToLower(strings.TrimSpace(a.After))
	if a.Open != nil {
		a.Open.Query = strings.TrimSpace(a.Open.Query)
		a.Open.View = strings.TrimSpace(a.Open.View)
		if a.Open.Query == "" && a.Open.View == "" {
			a.Open = nil
		}
	}
	if a.Key == "" {
		issues = append(issues, Issue{Message: prefix + ": key is required"})
	} else {
		issues = append(issues, checkActionKey(prefix, a.Key)...)
	}
	if a.Label == "" {
		issues = append(issues, Issue{Message: prefix + ": label is required"})
	}
	hasInvoke := a.Invoke != ""
	hasOpen := a.Open != nil
	create, createIssues := normalizeActionCreate(a.Create, prefix)
	issues = append(issues, createIssues...)
	a.Create = create
	hasCreate := a.IsCreate()
	nKind := 0
	if hasInvoke {
		nKind++
	}
	if hasOpen {
		nKind++
	}
	if hasCreate {
		nKind++
	}
	switch {
	case nKind > 1:
		issues = append(issues, Issue{Message: prefix + ": set exactly one of invoke, open, or create"})
	case nKind == 0:
		issues = append(issues, Issue{Message: prefix + ": set exactly one of invoke, open, or create"})
	}
	if hasInvoke {
		if !validCommandID(a.Invoke) {
			issues = append(issues, Issue{Message: fmt.Sprintf("%s: invoke %q is not an rvn api command name", prefix, a.Invoke)})
		} else if _, blocked := nonInvokableCommands[a.Invoke]; blocked {
			issues = append(issues, Issue{Message: fmt.Sprintf("%s: command %q cannot be invoked via rvn api", prefix, a.Invoke)})
		}
	}
	if hasOpen {
		q, v := a.Open.Query, a.Open.View
		if q != "" && v != "" {
			issues = append(issues, Issue{Message: prefix + ": open must set exactly one of query or view"})
		}
	}
	if hasCreate {
		if len(a.Args) > 0 {
			issues = append(issues, Issue{Message: prefix + ": create cannot set args"})
		}
		if len(a.Inputs) > 0 {
			issues = append(issues, Issue{Message: prefix + ": create cannot set inputs"})
		}
	}
	if a.After == "" {
		a.After = AfterRefresh
	}
	switch a.After {
	case AfterRefresh, AfterExit, AfterNone:
	default:
		issues = append(issues, Issue{Message: fmt.Sprintf("%s: unknown after %q (refresh, exit, none)", prefix, a.After)})
	}
	if a.Args != nil {
		clean := make(map[string]any, len(a.Args))
		for k, val := range a.Args {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			clean[k] = val
		}
		a.Args = clean
	}
	ins, inIssues := normalizeInputs(a.Inputs)
	for _, is := range inIssues {
		is.Message = prefix + ": " + is.Message
		issues = append(issues, is)
	}
	a.Inputs = ins
	allowed := a.inputNameSet()
	for _, s := range a.templateStrings() {
		if err := ValidateTemplateInputs(s, allowed); err != nil {
			issues = append(issues, Issue{Message: prefix + ": " + err.Error()})
		}
	}
	return a, issues
}

func (a Action) templateStrings() []string {
	var out []string
	for _, v := range a.ArgStrings() {
		out = append(out, v)
	}
	if a.Open != nil {
		if a.Open.Query != "" {
			out = append(out, a.Open.Query)
		}
		if a.Open.View != "" {
			out = append(out, a.Open.View)
		}
	}
	if a.Create != nil {
		for _, v := range a.Create.Fields {
			out = append(out, v)
		}
	}
	return out
}

func checkActionKey(prefix, key string) []Issue {
	if key == " " || strings.EqualFold(key, "space") {
		return []Issue{{Message: prefix + `: key "space" is reserved for navigation`}}
	}
	if ReservedActionKey(key) {
		return []Issue{{Message: fmt.Sprintf("%s: key %q is reserved for navigation", prefix, key)}}
	}
	if OverrideActionKey(key) {
		return []Issue{{
			Level:   IssueWarning,
			Message: fmt.Sprintf("%s: key %q overrides a built-in binding for this view", prefix, key),
		}}
	}
	return nil
}

func validCommandID(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// ReservedActionKey reports keys that custom actions may not bind.
func ReservedActionKey(key string) bool {
	k := strings.TrimSpace(key)
	if k == "" {
		return true
	}
	if _, ok := reservedActionKeys[k]; ok {
		return true
	}
	if len(k) > 1 {
		if _, ok := reservedActionKeys[strings.ToLower(k)]; ok {
			return true
		}
	}
	return false
}

// OverrideActionKey reports built-in single-key bindings that a view action
// may replace. config check warns; the custom key wins in that view.
func OverrideActionKey(key string) bool {
	_, ok := overrideActionKeys[key]
	return ok
}

var reservedActionKeys = map[string]struct{}{
	"esc": {}, "enter": {}, "tab": {}, "shift+tab": {}, "backspace": {},
	"space": {}, " ": {},
	"ctrl+c": {}, "ctrl+d": {}, "ctrl+u": {},
	"ctrl+h": {}, "ctrl+j": {}, "ctrl+k": {}, "ctrl+l": {}, "ctrl+w": {},
	"ctrl+o": {}, "ctrl+i": {}, "ctrl+a": {}, "ctrl+p": {},
	"j": {}, "k": {}, "h": {}, "l": {},
	"up": {}, "down": {}, "left": {}, "right": {},
	"g": {}, "G": {},
	"q": {}, "?": {}, "/": {}, ":": {},
	"v": {}, "V": {},
	"a": {}, "s": {}, // Space a add-trait / set-field
}

var overrideActionKeys = map[string]struct{}{
	"x": {}, "H": {}, "L": {},
	"n": {}, "N": {}, "p": {}, "r": {}, "e": {}, "S": {},
	",": {}, ".": {},
}

var nonInvokableCommands = map[string]struct{}{
	"path": {}, "api": {}, "mcp_serve": {}, "lsp": {},
	"mcp_install": {}, "mcp_remove": {}, "mcp_status": {}, "mcp_show": {},
	"config": {}, "vault": {}, "template": {},
}

// CommandSet is a set of rvn api command ids from GET /v1/commands, or from
// KnownInvokeCommands when no live catalog is available.
func CommandSet(ids []string) map[string]struct{} {
	if len(ids) == 0 {
		return nil
	}
	out := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		out[id] = struct{}{}
	}
	return out
}

// KnownInvokeCommands is the snapshot of the rvn api command surface Perch
// uses when GET /v1/commands is unavailable. Names match POST /v1/invoke ids.
var KnownInvokeCommands = map[string]struct{}{
	"add": {}, "backlinks": {}, "daily": {}, "date": {}, "delete": {},
	"edit": {}, "import": {}, "move": {}, "new": {}, "objects": {},
	"open": {}, "query": {}, "query_saved_get": {}, "query_saved_list": {},
	"query_saved_remove": {}, "query_saved_set": {}, "read": {},
	"reclassify": {}, "restore": {}, "schema": {},
	"schema_add_field": {}, "schema_add_trait": {}, "schema_add_type": {},
	"schema_convert_field": {}, "schema_convert_trait": {},
	"schema_remove_field": {}, "schema_remove_trait": {}, "schema_remove_type": {},
	"schema_rename_field": {}, "schema_rename_type": {},
	"schema_template_bind": {}, "schema_template_remove": {},
	"schema_template_set": {}, "schema_template_unbind": {},
	"schema_update_field": {}, "schema_update_trait": {}, "schema_update_type": {},
	"search": {}, "section_create": {}, "section_delete": {},
	"section_move": {}, "section_rename": {},
	"set": {}, "trash_empty": {}, "trash_list": {}, "unset": {}, "update": {}, "write": {},
	"check": {}, "check_fix": {}, "reindex": {}, "skill_install": {}, "skill_remove": {},
	"outlinks": {}, "resolve": {}, "vault_stats": {},
	"template_list": {}, "template_write": {}, "template_delete": {},
	"schema_template_list": {}, "schema_template_get": {},
}

// DestructiveCommands always use the dry-run / confirm path, even when
// confirm = false.
var DestructiveCommands = map[string]struct{}{
	"delete": {}, "move": {}, "restore": {}, "trash_empty": {}, "section_delete": {},
	"schema_rename_field": {}, "schema_rename_type": {},
	"schema_remove_field": {}, "schema_remove_trait": {}, "schema_remove_type": {},
	"schema_convert_field": {}, "schema_convert_trait": {},
}

// DryRunCommands accept a dry-run argument for the preview step.
var DryRunCommands = map[string]struct{}{
	"delete": {}, "move": {}, "update": {}, "set": {}, "add": {},
}

func (a Action) Destructive() bool {
	if !a.IsInvoke() {
		return false
	}
	_, ok := DestructiveCommands[a.Invoke]
	return ok
}

func (a Action) SupportsDryRun() bool {
	if !a.IsInvoke() {
		return false
	}
	_, ok := DryRunCommands[a.Invoke]
	return ok
}

func actionIssuesForView(name string, v View, views map[string]View) []Issue {
	_, issues := normalizeActions(v.Actions)
	out := make([]Issue, 0, len(issues))
	for _, is := range issues {
		is.Message = "views." + name + ": " + is.Message
		out = append(out, is)
	}
	for i, a := range v.Actions {
		if a.OpenView() == "" {
			continue
		}
		if _, ok := views[a.OpenView()]; ok {
			continue
		}
		out = append(out, Issue{
			Message: fmt.Sprintf("views.%s: actions[%d]: unknown view %q", name, i, a.OpenView()),
		})
	}
	return out
}

func actionCommandIssues(name string, v View, known map[string]struct{}) []Issue {
	if len(known) == 0 {
		return nil
	}
	var out []Issue
	for i, a := range v.Actions {
		cmd := strings.TrimSpace(a.Invoke)
		if cmd == "" {
			continue
		}
		if !validCommandID(cmd) {
			continue
		}
		if _, blocked := nonInvokableCommands[cmd]; blocked {
			continue
		}
		if _, ok := known[cmd]; ok {
			continue
		}
		out = append(out, Issue{
			Message: fmt.Sprintf("views.%s: actions[%d]: unknown command %q", name, i, cmd),
		})
	}
	return out
}

// PrepareInvokeArgs renders templates, injects the row identity for known
// command argument names, and coerces fields-json / bool flags.
func PrepareInvokeArgs(command string, args map[string]string, row Row) (map[string]any, error) {
	command = strings.TrimSpace(command)
	out := map[string]any{}
	for k, raw := range args {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		s, err := RenderTemplate(raw, row)
		if err != nil {
			return nil, err
		}
		out[k] = coerceArg(k, s)
	}
	injectIdentity(command, out, row.ID)
	promoteSetFields(command, out)
	return out, nil
}

func coerceArg(key, s string) any {
	switch key {
	case "dry-run", "confirm", "force", "update-refs", "stdin", "skip-type-check", "required":
		if b, ok := parseBoolish(s); ok {
			return b
		}
	case "fields-json":
		if s == "" {
			return map[string]any{}
		}
		var v any
		if json.Unmarshal([]byte(s), &v) == nil {
			return v
		}
	case "fields":
		return splitCommaArgs(s)
	}
	return s
}

func parseBoolish(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "1":
		return true, true
	case "false", "no", "0":
		return false, true
	}
	return false, false
}

func splitCommaArgs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func injectIdentity(command string, args map[string]any, id string) {
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	switch command {
	case "update":
		if _, ok := args["trait_ids"]; ok {
			return
		}
		setIfMissing(args, "ref", id)
	case "set", "unset", "delete", "reclassify", "read", "backlinks":
		setIfMissing(args, "reference", id)
	case "move":
		setIfMissing(args, "source", id)
	}
}

func setIfMissing(args map[string]any, key, val string) {
	if _, ok := args[key]; ok {
		return
	}
	args[key] = val
}

func promoteSetFields(command string, args map[string]any) {
	if command != "set" {
		return
	}
	if _, ok := args["fields-json"]; ok {
		return
	}
	fields := map[string]any{}
	for k, v := range args {
		switch k {
		case "reference", "dry-run", "confirm", "stdin", "fields", "field":
			continue
		default:
			fields[k] = v
			delete(args, k)
		}
	}
	if len(fields) > 0 {
		args["fields-json"] = fields
	}
}

func encodeActions(name string, actions []Action) string {
	if len(actions) == 0 {
		return ""
	}
	var b strings.Builder
	for _, a := range actions {
		fmt.Fprintf(&b, "\n[[views.%s.actions]]\n", tomlKey(name))
		fmt.Fprintf(&b, "key = %s\n", tomlString(a.Key))
		fmt.Fprintf(&b, "label = %s\n", tomlString(a.Label))
		if a.IsInvoke() {
			fmt.Fprintf(&b, "invoke = %s\n", tomlString(a.Invoke))
			if len(a.Args) > 0 {
				b.WriteString("args = " + encodeArgMap(a.Args) + "\n")
			}
			if encoded := encodeInputList(a.Inputs); encoded != "" {
				b.WriteString("inputs = " + encoded + "\n")
			}
			if a.Confirm {
				b.WriteString("confirm = true\n")
			}
			if a.AfterMode() != AfterRefresh {
				fmt.Fprintf(&b, "after = %s\n", tomlString(a.AfterMode()))
			}
			continue
		}
		if a.IsCreate() {
			fmt.Fprintf(&b, "create = %s\n", encodeCreateInline(a.Create))
			continue
		}
		if a.Open != nil {
			if a.Open.Query != "" {
				fmt.Fprintf(&b, "open = { query = %s }\n", tomlString(a.Open.Query))
			} else if a.Open.View != "" {
				fmt.Fprintf(&b, "open = { view = %s }\n", tomlString(a.Open.View))
			}
		}
		if encoded := encodeInputList(a.Inputs); encoded != "" {
			b.WriteString("inputs = " + encoded + "\n")
		}
	}
	return b.String()
}

func encodeInputList(ins []ActionInput) string {
	if len(ins) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("[")
	for i, in := range ins {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(encodeInputInline(in))
	}
	b.WriteString("]")
	return b.String()
}

func encodeInputInline(in ActionInput) string {
	var parts []string
	parts = append(parts, "name = "+tomlString(in.Name))
	if in.Kind != "" {
		parts = append(parts, "kind = "+tomlString(in.Kind))
	}
	if in.Schema != "" {
		parts = append(parts, "schema = "+tomlString(in.Schema))
	}
	if in.Prompt != "" {
		parts = append(parts, "prompt = "+tomlString(in.Prompt))
	}
	if in.Default != "" {
		parts = append(parts, "default = "+tomlString(in.Default))
	}
	if in.Required != nil {
		if *in.Required {
			parts = append(parts, "required = true")
		} else {
			parts = append(parts, "required = false")
		}
	}
	if len(in.Options) > 0 {
		var opts []string
		for _, o := range in.Options {
			opts = append(opts, tomlString(o))
		}
		parts = append(parts, "options = ["+strings.Join(opts, ", ")+"]")
	}
	if in.Format != "" {
		parts = append(parts, "format = "+tomlString(in.Format))
	}
	if in.Query != "" {
		parts = append(parts, "query = "+tomlString(in.Query))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func encodeArgMap(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("{ ")
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s = %s", tomlKey(k), tomlString(argString(m[k])))
	}
	b.WriteString(" }")
	return b.String()
}
