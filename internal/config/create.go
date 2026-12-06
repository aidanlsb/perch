package config

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aidanlsb/perch/internal/api"
)

const (
	AfterCreateSelect = "select"
	AfterCreateOpen   = "open"
	AfterCreateEdit   = "edit"
)

// Create is the [create] table: pinned type shortcuts under Space c.
type Create struct {
	Keys map[string]string `toml:"keys" json:"keys,omitempty"`
}

// ActionCreate is create = { type, fields } on a view action.
type ActionCreate struct {
	Type   string            `toml:"type" json:"type"`
	Fields map[string]string `toml:"fields,omitempty" json:"fields,omitempty"`
}

// SchemaLeaderKeys are the built-in Space c bindings. [create.keys] may not
// reuse them: pinned keys sit beside these, not on top of them.
var SchemaLeaderKeys = map[string]struct{}{
	"n": {},
	"a": {},
	"s": {},
	"T": {},
	"f": {},
	"A": {},
	"r": {},
	"F": {},
}

func (a Action) IsCreate() bool {
	return a.Create != nil && strings.TrimSpace(a.Create.Type) != ""
}

func (a Action) CreateType() string {
	if a.Create == nil {
		return ""
	}
	return strings.TrimSpace(a.Create.Type)
}

func (a Action) CreateFields() map[string]string {
	if a.Create == nil || len(a.Create.Fields) == 0 {
		return nil
	}
	out := make(map[string]string, len(a.Create.Fields))
	for k, v := range a.Create.Fields {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		out[k] = v
	}
	return out
}

func NormalizeAfterCreate(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return AfterCreateSelect, nil
	}
	switch s {
	case AfterCreateSelect, AfterCreateOpen, AfterCreateEdit:
		return s, nil
	default:
		return "", fmt.Errorf("unknown after_create %q (select, open, edit)", s)
	}
}

func (f *File) AfterCreateMode() string {
	if f == nil {
		return AfterCreateSelect
	}
	s, err := NormalizeAfterCreate(f.AfterCreate)
	if err != nil {
		return AfterCreateSelect
	}
	return s
}

func (v View) AfterCreateMode(global string) string {
	if s := strings.TrimSpace(v.AfterCreate); s != "" {
		n, err := NormalizeAfterCreate(s)
		if err != nil {
			return AfterCreateSelect
		}
		return n
	}
	g := strings.ToLower(strings.TrimSpace(global))
	if g == "" {
		return AfterCreateSelect
	}
	n, err := NormalizeAfterCreate(g)
	if err != nil {
		return AfterCreateSelect
	}
	return n
}

func (f *File) CreateKeys() map[string]string {
	if f == nil || f.Create.Keys == nil {
		return nil
	}
	return f.Create.Keys
}

// PinnedCreateKeys returns [create.keys] entries sorted by key.
func (f *File) PinnedCreateKeys() [][2]string {
	keys := f.CreateKeys()
	if len(keys) == 0 {
		return nil
	}
	out := make([][2]string, 0, len(keys))
	for k, typ := range keys {
		out = append(out, [2]string{k, typ})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] == out[j][0] {
			return out[i][1] < out[j][1]
		}
		return out[i][0] < out[j][0]
	})
	return out
}

func (f *File) CreateTypeForKey(key string) (string, bool) {
	keys := f.CreateKeys()
	if len(keys) == 0 {
		return "", false
	}
	typ, ok := keys[key]
	if !ok || strings.TrimSpace(typ) == "" {
		return "", false
	}
	return typ, true
}

func (f *File) PinForType(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return ""
	}
	for _, pair := range f.PinnedCreateKeys() {
		if pair[1] == typeName {
			return pair[0]
		}
	}
	return ""
}

func normalizeCreate(c Create) (Create, []Issue) {
	var issues []Issue
	if len(c.Keys) == 0 {
		c.Keys = nil
		return c, nil
	}
	clean := make(map[string]string, len(c.Keys))
	seenType := map[string]string{}
	for k, typ := range c.Keys {
		k = strings.TrimSpace(k)
		typ = strings.TrimSpace(typ)
		prefix := fmt.Sprintf("create.keys.%s", k)
		if k == "" {
			issues = append(issues, Issue{Message: "create.keys: key is required"})
			continue
		}
		if utf8.RuneCountInString(k) != 1 {
			issues = append(issues, Issue{Message: fmt.Sprintf("%s: key must be a single character", prefix)})
			continue
		}
		if _, reserved := SchemaLeaderKeys[k]; reserved {
			issues = append(issues, Issue{Message: fmt.Sprintf("%s: key %q is reserved for the schema leader", prefix, k)})
			continue
		}
		if k == " " || strings.EqualFold(k, "space") {
			issues = append(issues, Issue{Message: prefix + `: key "space" is reserved`})
			continue
		}
		if typ == "" {
			issues = append(issues, Issue{Message: prefix + ": type is required"})
			continue
		}
		if !validFieldName(typ) {
			issues = append(issues, Issue{Message: fmt.Sprintf("%s: invalid type name %q", prefix, typ)})
			continue
		}
		if prev, ok := seenType[typ]; ok {
			issues = append(issues, Issue{
				Level:   IssueWarning,
				Message: fmt.Sprintf("%s: type %q is also pinned to %q", prefix, typ, prev),
			})
		} else {
			seenType[typ] = k
		}
		clean[k] = typ
	}
	c.Keys = clean
	return c, issues
}

func normalizeActionCreate(c *ActionCreate, prefix string) (*ActionCreate, []Issue) {
	if c == nil {
		return nil, nil
	}
	var issues []Issue
	c.Type = strings.TrimSpace(c.Type)
	if c.Type == "" {
		issues = append(issues, Issue{Message: prefix + ": create.type is required"})
		return c, issues
	}
	if !validFieldName(c.Type) {
		issues = append(issues, Issue{Message: fmt.Sprintf("%s: invalid create type %q", prefix, c.Type)})
	}
	if c.Fields != nil {
		clean := make(map[string]string, len(c.Fields))
		for k, v := range c.Fields {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			if !validFieldName(k) {
				issues = append(issues, Issue{Message: fmt.Sprintf("%s: invalid create field %q", prefix, k)})
				continue
			}
			if err := ValidateTemplate(v); err != nil {
				issues = append(issues, Issue{Message: prefix + ": create.fields." + k + ": " + err.Error()})
			}
			clean[k] = v
		}
		c.Fields = clean
	}
	return c, issues
}

func createKeyIssues(c Create) []Issue {
	_, issues := normalizeCreate(c)
	return issues
}

func afterCreateIssue(prefix, raw string) []Issue {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	if _, err := NormalizeAfterCreate(raw); err != nil {
		msg := err.Error()
		if prefix != "" {
			msg = prefix + ": " + msg
		}
		return []Issue{{Message: msg}}
	}
	return nil
}

func createSchemaIssues(f *File, schema api.Schema) []Issue {
	if f == nil || len(schema.Types) == 0 {
		return nil
	}
	var out []Issue
	for _, pair := range f.PinnedCreateKeys() {
		if _, ok := schema.Types[pair[1]]; ok {
			continue
		}
		out = append(out, Issue{
			Level:   IssueWarning,
			Message: fmt.Sprintf("create.keys.%s: unknown type %q", pair[0], pair[1]),
		})
	}
	for _, name := range f.ViewNames() {
		v := f.Views[name]
		for i, a := range v.Actions {
			typ := a.CreateType()
			if typ == "" {
				continue
			}
			if _, ok := schema.Types[typ]; ok {
				continue
			}
			out = append(out, Issue{
				Level:   IssueWarning,
				Message: fmt.Sprintf("views.%s: actions[%d]: unknown create type %q", name, i, typ),
			})
		}
	}
	return out
}

func encodeCreateInline(c *ActionCreate) string {
	if c == nil || strings.TrimSpace(c.Type) == "" {
		return ""
	}
	if len(c.Fields) == 0 {
		return "{ type = " + tomlString(c.Type) + " }"
	}
	return "{ type = " + tomlString(c.Type) + ", fields = " + encodeInlineMap(c.Fields) + " }"
}
