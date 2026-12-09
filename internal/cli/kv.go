package cli

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/aidanlsb/perch/internal/config"
)

var layoutKey = regexp.MustCompile(`(?:^|,)(kind|group_by|group-by|granularity|sort|filter|fields|hide|view|name|source|type|query|id|bind|inputs|split|schema|prompt|default|required|options|format|label|invoke|after|create|key|limit|weight)=`)

func parseKVList(vals []string) (map[string]string, error) {
	out := map[string]string{}
	for _, raw := range vals {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		pairs, err := splitSimpleKV(raw)
		if err != nil {
			return nil, err
		}
		for k, v := range pairs {
			out[k] = v
		}
	}
	return out, nil
}

func splitSimpleKV(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fail(CodeInvalidInput, "expected k=v, got "+part)
		}
		out[strings.TrimSpace(k)] = v
	}
	return out, nil
}

func splitLayoutKV(s string) (map[string]string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return map[string]string{}, nil
	}
	out := map[string]string{}
	start := 0
	for start < len(s) {
		eq := strings.IndexByte(s[start:], '=')
		if eq < 0 {
			return nil, fail(CodeInvalidInput, "expected k=v, got "+s[start:])
		}
		key := strings.TrimSpace(s[start : start+eq])
		if key == "" {
			return nil, fail(CodeInvalidInput, "empty key in "+s)
		}
		rest := s[start+eq+1:]
		val, consumed := nextLayoutValue(rest)
		out[strings.ReplaceAll(key, "-", "_")] = val
		start = start + eq + 1 + consumed
		if start < len(s) && s[start] == ',' {
			start++
		}
	}
	return out, nil
}

func nextLayoutValue(rest string) (string, int) {
	if rest == "" {
		return "", 0
	}
	idx := -1
	for _, m := range layoutKey.FindAllStringIndex(","+rest, -1) {
		if m[0] == 0 {
			continue
		}
		idx = m[0] - 1
		break
	}
	if idx < 0 {
		return strings.TrimSpace(rest), len(rest)
	}
	return strings.TrimSpace(rest[:idx]), idx
}

func parsePresent(s string) (config.Present, string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return config.Present{Kind: config.KindList}, "", nil
	}
	if !strings.Contains(s, "=") {
		kind := strings.ToLower(s)
		switch kind {
		case config.KindList, config.KindBoard, config.KindDate, config.KindCalendar, config.KindLinks:
			return config.Present{Kind: kind}, "", nil
		default:
			return config.Present{}, s, nil
		}
	}
	kv, err := splitLayoutKV(s)
	if err != nil {
		return config.Present{}, "", err
	}
	p := config.Present{
		Kind:        kv["kind"],
		GroupBy:     firstKV(kv, "group_by", "group-by"),
		Granularity: kv["granularity"],
		Sort:        kv["sort"],
		Filter:      kv["filter"],
	}
	if f := kv["fields"]; f != "" {
		p.Fields = splitFields(f)
	}
	if h := kv["hide"]; h != "" {
		p.Hide = splitFields(h)
	}
	if lim := kv["limit"]; lim != "" {
		n, err := parseNonNegInt(lim, "limit")
		if err != nil {
			return config.Present{}, "", err
		}
		p.Limit = n
	}
	if strings.TrimSpace(p.Kind) == "" {
		return config.Present{}, "", fail(CodeInvalidInput, "kind is required (list, board, date, calendar, links)")
	}
	return p, "", nil
}

func parseNonNegInt(s, name string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 {
		return 0, fail(CodeInvalidInput, name+" must be a non-negative integer")
	}
	return n, nil
}

func firstKV(kv map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := kv[k]; v != "" {
			return v
		}
	}
	return ""
}

func splitFields(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	sep := ","
	if strings.Contains(s, "+") && !strings.Contains(s, ",") {
		sep = "+"
	}
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parsePanelFlag(s string) (config.Panel, error) {
	kv, err := splitLayoutKV(s)
	if err != nil {
		return config.Panel{}, err
	}
	p := config.Panel{
		View:  kv["view"],
		Type:  kv["type"],
		Query: kv["query"],
		Bind:  kv["bind"],
		Split: kv["split"],
		ID:    kv["id"],
		Name:  kv["name"],
	}
	if w := kv["weight"]; w != "" {
		n, err := parseNonNegInt(w, "weight")
		if err != nil {
			return config.Panel{}, err
		}
		p.Weight = n
	}
	if raw := kv["inputs"]; raw != "" {
		ins, err := splitSimpleKV(raw)
		if err != nil {
			return config.Panel{}, err
		}
		p.Inputs = ins
	}
	if kind := kv["kind"]; kind != "" || kv["group_by"] != "" || kv["fields"] != "" || kv["hide"] != "" || kv["sort"] != "" || kv["filter"] != "" || kv["granularity"] != "" || kv["limit"] != "" {
		p.Present = config.Present{
			Kind:        kind,
			GroupBy:     firstKV(kv, "group_by", "group-by"),
			Granularity: kv["granularity"],
			Sort:        kv["sort"],
			Filter:      kv["filter"],
		}
		if f := kv["fields"]; f != "" {
			p.Fields = splitFields(f)
		}
		if h := kv["hide"]; h != "" {
			p.Hide = splitFields(h)
		}
		if lim := kv["limit"]; lim != "" {
			n, err := parseNonNegInt(lim, "limit")
			if err != nil {
				return config.Panel{}, err
			}
			p.Limit = n
		}
	}
	if p.View == "" && p.Type == "" && p.Query == "" && p.Split == "" && len(p.Panels) == 0 {
		return config.Panel{}, fail(CodeInvalidInput, "panel needs view=, type=, query=, or split=")
	}
	if p.View == "" && (p.Type != "" || p.Query != "") && strings.TrimSpace(p.Kind) == "" {
		p.Kind = config.KindList
	}
	return p, nil
}

func parseLayoutSnippet(raw string) (config.Layout, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return config.Layout{}, fail(CodeInvalidInput, "empty --from snippet")
	}
	if raw == "-" {
		b, err := os.ReadFile("/dev/stdin")
		if err != nil {
			return config.Layout{}, fail(CodeFileReadError, err.Error())
		}
		raw = string(b)
	} else if looksLikePath(raw) {
		if b, err := os.ReadFile(raw); err == nil {
			raw = string(b)
		}
	}
	raw = strings.TrimSpace(raw)
	var l config.Layout
	if strings.HasPrefix(raw, "{") {
		if err := json.Unmarshal([]byte(raw), &l); err != nil {
			return config.Layout{}, fail(CodeInvalidJSON, err.Error())
		}
		return l, nil
	}
	if _, err := toml.Decode(raw, &l); err != nil {
		return config.Layout{}, fail(CodeInvalidInput, err.Error())
	}
	return l, nil
}

func looksLikePath(s string) bool {
	if strings.Contains(s, "\n") {
		return false
	}
	if strings.Contains(s, "/") || strings.HasSuffix(s, ".toml") || strings.HasSuffix(s, ".json") {
		return true
	}
	if _, err := os.Stat(s); err == nil {
		return true
	}
	return false
}

func parseAction(p parsedArgs) (config.Action, error) {
	a := config.Action{
		Key:     strings.TrimSpace(p.Val["key"]),
		Label:   strings.TrimSpace(p.Val["label"]),
		Invoke:  strings.TrimSpace(p.Val["invoke"]),
		Confirm: p.Bool["confirm"],
		After:   strings.TrimSpace(p.Val["after"]),
	}
	if a.Key == "" {
		return a, fail(CodeMissingArgument, "action --key is required")
	}
	if a.Label == "" {
		return a, fail(CodeMissingArgument, "action --label is required")
	}
	args, err := parseKVList(p.All["args"])
	if err != nil {
		return a, err
	}
	if len(args) > 0 {
		a.Args = map[string]any{}
		for k, v := range args {
			a.Args[k] = v
		}
	}
	for _, raw := range p.All["input"] {
		in, err := parseActionInput(raw)
		if err != nil {
			return a, err
		}
		a.Inputs = append(a.Inputs, in)
	}
	openSpec := strings.TrimSpace(p.Val["open"])
	createSpec := strings.TrimSpace(p.Val["create"])
	nKind := 0
	if a.Invoke != "" {
		nKind++
	}
	if openSpec != "" {
		nKind++
	}
	if createSpec != "" {
		nKind++
	}
	if nKind != 1 {
		return a, fail(CodeInvalidArgs, "action needs exactly one of --invoke, --open, or --create")
	}
	if openSpec != "" {
		open, err := parseActionOpen(openSpec)
		if err != nil {
			return a, err
		}
		a.Open = open
	}
	if createSpec != "" {
		create, err := parseActionCreate(createSpec, p.All["fields"])
		if err != nil {
			return a, err
		}
		a.Create = create
	}
	return a, nil
}

func parseActionOpen(s string) (*config.ActionOpen, error) {
	kv, err := splitLayoutKV(s)
	if err != nil {
		return nil, err
	}
	q := strings.TrimSpace(kv["query"])
	v := strings.TrimSpace(kv["view"])
	if q == "" && v == "" {
		return nil, fail(CodeInvalidInput, "--open needs query= or view=")
	}
	if q != "" && v != "" {
		return nil, fail(CodeInvalidInput, "--open must set exactly one of query or view")
	}
	return &config.ActionOpen{Query: q, View: v}, nil
}

func parseActionCreate(s string, fieldVals []string) (*config.ActionCreate, error) {
	kv, err := splitLayoutKV(s)
	if err != nil {
		return nil, err
	}
	typ := strings.TrimSpace(firstKV(kv, "type"))
	if typ == "" {
		return nil, fail(CodeInvalidInput, "--create needs type=")
	}
	fields, err := parseKVList(fieldVals)
	if err != nil {
		return nil, err
	}
	if extra := strings.TrimSpace(kv["fields"]); extra != "" {
		more, err := splitSimpleKV(extra)
		if err != nil {
			return nil, err
		}
		if fields == nil {
			fields = map[string]string{}
		}
		for k, v := range more {
			fields[k] = v
		}
	}
	return &config.ActionCreate{Type: typ, Fields: fields}, nil
}

func parseActionInput(s string) (config.ActionInput, error) {
	kv, err := splitLayoutKV(s)
	if err != nil {
		return config.ActionInput{}, err
	}
	in := config.ActionInput{
		Name:    strings.TrimSpace(kv["name"]),
		Kind:    strings.TrimSpace(kv["kind"]),
		Schema:  strings.TrimSpace(kv["schema"]),
		Prompt:  strings.TrimSpace(kv["prompt"]),
		Default: strings.TrimSpace(kv["default"]),
		Format:  strings.TrimSpace(kv["format"]),
		Query:   strings.TrimSpace(kv["query"]),
	}
	if in.Name == "" {
		return in, fail(CodeInvalidInput, "input needs name=")
	}
	if raw, ok := kv["required"]; ok {
		b, err := parseTrueFalse(raw)
		if err != nil {
			return in, err
		}
		in.Required = &b
	}
	if opts := kv["options"]; opts != "" {
		in.Options = splitFields(opts)
	}
	return in, nil
}

func parseTrueFalse(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "1":
		return true, nil
	case "false", "no", "0":
		return false, nil
	default:
		return false, fail(CodeInvalidInput, "expected true or false, got "+s)
	}
}
