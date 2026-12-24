package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/aidanlsb/perch/internal/config"
)

const viewsUsage = `perch views list|show <name>|add <name>|rm <name>|action add|rm|after-create

  list                      List named views
  show <name>               Print one view
  add <name>                Create a view
  rm <name>                 Delete a view
  action add <view>         Add a [[views.<view>.actions]] hotkey
  action rm <view> --key k  Remove that hotkey
  after-create <name> mode  Per-view after_create (select, open, edit)

add flags:
  --type string        Schema type name (schema for columns/grouping)
  --query string       Raven saved query name (source when set)
  --inputs k=v         Repeatable. Also accepts comma-separated pairs
  --present spec       kind=board,group_by=state,fields=title,state,hide=id
                       or a kind word (list, board, date). May include
                       sort=when desc and limit=N
  --project json       Columns from related rows, as in rvn query --project:
                       {"due":{"query":"trait:due at($t)","select":"value"}}
  --after-create mode  select (default), open, or edit

action add flags:
  --key string         Hotkey (required)
  --label string       Label (required)
  --invoke command     POST /v1/invoke command id
  --open query=...|view=...
  --create type=...    Opens the create form
  --args k=v           Invoke args (repeatable)
  --fields k=v         create.fields templates (repeatable)
  --input spec         Repeatable. name=date,schema=trait:due,prompt=Due
  --after refresh|exit|none
  --confirm            Require confirmation

At least one of --type or --query is required on add; both is allowed
(query is the source, type names the schema). --source is rejected.
Exactly one of --invoke, --open, or --create is required on action add.

rm of a view referenced by a layout fails unless --force (drops those panels).
`

func runViews(args []string, stdout, stderr io.Writer) error {
	p, err := parseArgs(args, argSpec{
		bools:   []string{"json", "force", "help", "h", "confirm"},
		vals:    []string{"config", "type", "query", "source", "layout", "present", "key", "label", "invoke", "open", "create", "after", "after-create", "project"},
		repeats: []string{"inputs", "input", "args", "fields"},
	})
	jsonOut := p.Bool["json"]
	if err != nil {
		return writeErr(stdout, stderr, jsonOut, err)
	}
	if p.Bool["help"] || len(p.Pos) == 0 {
		if jsonOut && len(p.Pos) == 0 && !p.Bool["help"] {
			return writeErr(stdout, stderr, true, fail(CodeInvalidArgs, "usage: perch views list|show|add|rm|action|after-create"))
		}
		fmt.Fprint(stderr, viewsUsage)
		return nil
	}
	path := resolveConfig(p)
	sub, rest := p.Pos[0], p.Pos[1:]
	var runErr error
	var data any
	var human string
	switch sub {
	case "list":
		if len(rest) > 0 {
			runErr = fail(CodeInvalidArgs, "views list takes no arguments")
			break
		}
		data, human, runErr = viewsList(path)
	case "show":
		var name string
		name, runErr = requireName(rest, "view")
		if runErr == nil {
			data, human, runErr = viewsShow(path, name)
		}
	case "add":
		var name string
		name, runErr = requireName(rest, "view")
		if runErr == nil {
			data, human, runErr = viewsAdd(path, name, p)
		}
	case "rm", "remove", "delete":
		var name string
		name, runErr = requireName(rest, "view")
		if runErr == nil {
			data, human, runErr = viewsRM(path, name, p.Bool["force"])
		}
	case "action":
		data, human, runErr = viewsAction(path, rest, p)
	case "after-create", "after_create":
		data, human, runErr = viewsAfterCreate(path, rest)
	default:
		runErr = fail(CodeCommandNotFound, "unknown views command "+sub)
	}
	if runErr != nil {
		return writeErr(stdout, stderr, jsonOut, runErr)
	}
	return writeOK(stdout, jsonOut, data, human)
}

func viewsList(path string) (any, string, error) {
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	items := make([]map[string]any, 0, len(f.Views))
	var lines []string
	for _, name := range f.ViewNames() {
		item := viewData(name, f.Views[name], f.ViewLine(name))
		items = append(items, item)
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", name, viewOrigin(f.Views[name]), f.Views[name].Kind))
	}
	return map[string]any{"views": items}, strings.Join(lines, "\n"), nil
}

func viewsShow(path, name string) (any, string, error) {
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	v, ok := f.Views[name]
	if !ok {
		return nil, "", fail(CodeNotFound, "view "+name+" not found")
	}
	data := viewData(name, v, f.ViewLine(name))
	return data, formatView(name, v), nil
}

func viewsAdd(path, name string, p parsedArgs) (any, string, error) {
	if strings.TrimSpace(p.Val["source"]) != "" {
		return nil, "", fail(CodeInvalidArgs, "--source was removed; use --type or --query")
	}
	typeName := strings.TrimSpace(p.Val["type"])
	queryName := strings.TrimSpace(p.Val["query"])
	if typeName == "" && queryName == "" {
		return nil, "", fail(CodeMissingArgument, "--type or --query is required")
	}
	inputs, err := parseKVList(p.All["inputs"])
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(p.Val["layout"]) != "" {
		return nil, "", fail(CodeInvalidArgs, "--layout was renamed to --present")
	}
	present, ref, err := parsePresent(p.Val["present"])
	if err != nil {
		return nil, "", err
	}
	if ref != "" {
		return nil, "", fail(CodeInvalidInput, "view --present is an inline spec (kind=board,group_by=...), not a layout name")
	}
	if raw := strings.TrimSpace(p.Val["project"]); raw != "" {
		if err := json.Unmarshal([]byte(raw), &present.Project); err != nil {
			return nil, "", fail(CodeInvalidJSON, "--project: "+err.Error())
		}
	}
	v := config.View{Type: typeName, Query: queryName, Inputs: inputs, Present: present}
	if after := strings.TrimSpace(p.Val["after-create"]); after != "" {
		n, err := config.NormalizeAfterCreate(after)
		if err != nil {
			return nil, "", fail(CodeInvalidInput, err.Error())
		}
		v.AfterCreate = n
	}
	if err := config.AddView(path, name, v); err != nil {
		return nil, "", err
	}
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	saved := f.Views[name]
	return viewData(name, saved, f.ViewLine(name)), "added view " + name, nil
}

func viewsRM(path, name string, force bool) (any, string, error) {
	if err := config.RemoveView(path, name, force); err != nil {
		return nil, "", err
	}
	return map[string]any{"name": name, "removed": true}, "removed view " + name, nil
}

func viewData(name string, v config.View, line int) map[string]any {
	out := map[string]any{
		"name": name,
		"kind": v.Kind,
	}
	if v.GroupBy != "" {
		out["group_by"] = v.GroupBy
	}
	if len(v.Fields) > 0 {
		out["fields"] = v.Fields
	}
	if len(v.Hide) > 0 {
		out["hide"] = v.Hide
	}
	if v.Sort != "" {
		out["sort"] = v.Sort
	}
	if v.Filter != "" {
		out["filter"] = v.Filter
	}
	if v.Granularity != "" {
		out["granularity"] = v.Granularity
	}
	if v.Limit > 0 {
		out["limit"] = v.Limit
	}
	if len(v.Project) > 0 {
		out["project"] = v.Project
	}
	if v.Type != "" {
		out["type"] = v.Type
	}
	if v.Query != "" {
		out["query"] = v.Query
	}
	if len(v.Inputs) > 0 {
		out["inputs"] = v.Inputs
	}
	if v.AfterCreate != "" {
		out["after_create"] = v.AfterCreate
	}
	if len(v.Actions) > 0 {
		out["actions"] = v.Actions
	}
	if line > 0 {
		out["line"] = line
	}
	return out
}

func viewsAction(path string, rest []string, p parsedArgs) (any, string, error) {
	if len(rest) == 0 {
		return nil, "", fail(CodeInvalidArgs, "usage: perch views action add|rm")
	}
	sub, rest := rest[0], rest[1:]
	switch sub {
	case "add":
		name, err := requireName(rest, "view")
		if err != nil {
			return nil, "", err
		}
		return viewsActionAdd(path, name, p)
	case "rm", "remove", "delete":
		return viewsActionRM(path, rest, p)
	default:
		return nil, "", fail(CodeCommandNotFound, "unknown views action command "+sub)
	}
}

func viewsActionAdd(path, name string, p parsedArgs) (any, string, error) {
	a, err := parseAction(p)
	if err != nil {
		return nil, "", err
	}
	if err := config.AddViewAction(path, name, a); err != nil {
		return nil, "", err
	}
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	saved := f.Views[name]
	return viewData(name, saved, f.ViewLine(name)), "added action " + a.Key + " on " + name, nil
}

func viewsActionRM(path string, rest []string, p parsedArgs) (any, string, error) {
	name, key, err := viewActionTarget(rest, p.Val["key"])
	if err != nil {
		return nil, "", err
	}
	if err := config.RemoveViewAction(path, name, key); err != nil {
		return nil, "", err
	}
	return map[string]any{"name": name, "key": key, "removed": true}, "removed action " + key + " on " + name, nil
}

func viewActionTarget(rest []string, keyFlag string) (name, key string, err error) {
	if len(rest) == 0 || strings.TrimSpace(rest[0]) == "" {
		return "", "", fail(CodeMissingArgument, "view name is required")
	}
	name = strings.TrimSpace(rest[0])
	key = strings.TrimSpace(keyFlag)
	switch len(rest) {
	case 1:
		if key == "" {
			return "", "", fail(CodeMissingArgument, "action --key is required")
		}
	case 2:
		if key != "" && strings.TrimSpace(rest[1]) != key {
			return "", "", fail(CodeInvalidArgs, "pass the key once (--key or a positional)")
		}
		if key == "" {
			key = strings.TrimSpace(rest[1])
		}
	default:
		return "", "", fail(CodeInvalidArgs, "unexpected argument "+rest[2])
	}
	return name, key, nil
}

func viewsAfterCreate(path string, rest []string) (any, string, error) {
	if len(rest) < 2 {
		return nil, "", fail(CodeMissingArgument, "usage: perch views after-create <name> <select|open|edit>")
	}
	if len(rest) > 2 {
		return nil, "", fail(CodeInvalidArgs, "unexpected argument "+rest[2])
	}
	name := strings.TrimSpace(rest[0])
	mode := strings.TrimSpace(rest[1])
	if err := config.SetViewAfterCreate(path, name, mode); err != nil {
		return nil, "", err
	}
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	saved := f.Views[name]
	return viewData(name, saved, f.ViewLine(name)), "after_create " + saved.AfterCreateMode("") + " on " + name, nil
}

func viewOrigin(v config.View) string {
	if q := strings.TrimSpace(v.Query); q != "" {
		return "query:" + q
	}
	return "type:" + v.Type
}

func formatView(name string, v config.View) string {
	var b strings.Builder
	fmt.Fprintf(&b, "name: %s", name)
	if v.Type != "" {
		fmt.Fprintf(&b, "\ntype: %s", v.Type)
	}
	if v.Query != "" {
		fmt.Fprintf(&b, "\nquery: %s", v.Query)
	}
	fmt.Fprintf(&b, "\nkind: %s", v.Kind)
	if v.GroupBy != "" {
		fmt.Fprintf(&b, "\ngroup_by: %s", v.GroupBy)
	}
	if len(v.Fields) > 0 {
		fmt.Fprintf(&b, "\nfields: %s", strings.Join(v.Fields, ", "))
	}
	if len(v.Hide) > 0 {
		fmt.Fprintf(&b, "\nhide: %s", strings.Join(v.Hide, ", "))
	}
	if v.Sort != "" {
		fmt.Fprintf(&b, "\nsort: %s", v.Sort)
	}
	if v.Filter != "" {
		fmt.Fprintf(&b, "\nfilter: %s", v.Filter)
	}
	if v.Granularity != "" {
		fmt.Fprintf(&b, "\ngranularity: %s", v.Granularity)
	}
	if v.Limit > 0 {
		fmt.Fprintf(&b, "\nlimit: %d", v.Limit)
	}
	names := make([]string, 0, len(v.Project))
	for name := range v.Project {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(&b, "\nproject %s: %s from %s", name, v.Project[name].Select, v.Project[name].Query)
	}
	if v.AfterCreate != "" {
		fmt.Fprintf(&b, "\nafter_create: %s", v.AfterCreate)
	}
	if len(v.Inputs) > 0 {
		fmt.Fprintf(&b, "\ninputs: %v", v.Inputs)
	}
	for _, a := range v.Actions {
		fmt.Fprintf(&b, "\naction %s: %s", a.Key, a.Label)
		if a.IsInvoke() {
			fmt.Fprintf(&b, " invoke %s", a.Invoke)
		} else if a.OpenQuery() != "" {
			fmt.Fprintf(&b, " open query %s", a.OpenQuery())
		} else if a.OpenView() != "" {
			fmt.Fprintf(&b, " open view %s", a.OpenView())
		}
	}
	return b.String()
}
