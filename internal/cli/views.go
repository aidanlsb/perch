package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/aidanlsb/perch/internal/config"
)

const viewsUsage = `perch views list|show <name>|add <name>|rm <name>

  list                 List named views
  show <name>          Print one view
  add <name>           Create a view
  rm <name>            Delete a view

add flags:
  --type string        Schema type name (mutually exclusive with --query)
  --query string       Raven saved query name (mutually exclusive with --type)
  --inputs k=v         Repeatable. Also accepts comma-separated pairs
  --layout spec        kind=board,group_by=state,fields=title,state,hide=id
                       or a kind word (list, board, date)

Exactly one of --type or --query is required. --source is rejected.

rm of a view referenced by a layout fails unless --force (drops those panels).
`

func runViews(args []string, stdout, stderr io.Writer) error {
	p, err := parseArgs(args, argSpec{
		bools:   []string{"json", "force", "help", "h"},
		vals:    []string{"config", "type", "query", "source", "layout"},
		repeats: []string{"inputs"},
	})
	jsonOut := p.Bool["json"]
	if err != nil {
		return writeErr(stdout, stderr, jsonOut, err)
	}
	if p.Bool["help"] || len(p.Pos) == 0 {
		if jsonOut && len(p.Pos) == 0 && !p.Bool["help"] {
			return writeErr(stdout, stderr, true, fail(CodeInvalidArgs, "usage: perch views list|show|add|rm"))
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
	if typeName != "" && queryName != "" {
		return nil, "", fail(CodeInvalidArgs, "--type and --query are mutually exclusive")
	}
	if typeName == "" && queryName == "" {
		return nil, "", fail(CodeMissingArgument, "--type or --query is required")
	}
	inputs, err := parseKVList(p.All["inputs"])
	if err != nil {
		return nil, "", err
	}
	present, ref, err := parsePresent(p.Val["layout"])
	if err != nil {
		return nil, "", err
	}
	if ref != "" {
		return nil, "", fail(CodeInvalidInput, "view --layout is an inline spec (kind=board,group_by=...), not a layout name")
	}
	v := config.View{Type: typeName, Query: queryName, Inputs: inputs, Present: present}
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
	if v.Type != "" {
		out["type"] = v.Type
	}
	if v.Query != "" {
		out["query"] = v.Query
	}
	if len(v.Inputs) > 0 {
		out["inputs"] = v.Inputs
	}
	if len(v.Actions) > 0 {
		out["actions"] = v.Actions
	}
	if line > 0 {
		out["line"] = line
	}
	return out
}

func viewOrigin(v config.View) string {
	if strings.TrimSpace(v.Query) != "" {
		return "query:" + v.Query
	}
	return "type:" + v.Type
}

func formatView(name string, v config.View) string {
	var b strings.Builder
	if v.Query != "" {
		fmt.Fprintf(&b, "name: %s\nquery: %s\nkind: %s", name, v.Query, v.Kind)
	} else {
		fmt.Fprintf(&b, "name: %s\ntype: %s\nkind: %s", name, v.Type, v.Kind)
	}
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
