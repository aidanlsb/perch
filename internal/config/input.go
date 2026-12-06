package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/dateparse"
)

const (
	InputKindText   = "text"
	InputKindDate   = "date"
	InputKindChoice = "choice"
	InputKindRef    = "ref"

	WidgetNone   = ""
	WidgetText   = "text"
	WidgetDate   = "date"
	WidgetChoice = "choice"
	WidgetBool   = "bool"
	WidgetRef    = "ref"
	WidgetNumber = "number"

	SchemaTrait = "trait"
	SchemaField = "field"
)

// ActionInput is one entry in an action's `inputs` list. Exactly one of Kind
// or Schema is required. Kind is never inferred from data or from arg names.
type ActionInput struct {
	Name     string   `toml:"name" json:"name"`
	Kind     string   `toml:"kind,omitempty" json:"kind,omitempty"`
	Schema   string   `toml:"schema,omitempty" json:"schema,omitempty"`
	Prompt   string   `toml:"prompt,omitempty" json:"prompt,omitempty"`
	Default  string   `toml:"default,omitempty" json:"default,omitempty"`
	Required *bool    `toml:"required,omitempty" json:"required,omitempty"`
	Options  []string `toml:"options,omitempty" json:"options,omitempty"`
	Format   string   `toml:"format,omitempty" json:"format,omitempty"`
	Query    string   `toml:"query,omitempty" json:"query,omitempty"`
}

// SchemaRef is an explicit binding to GET /v1/schema: trait:<name> or
// field:<type>.<field>.
type SchemaRef struct {
	Kind string // trait | field
	Type string // set for field
	Name string // trait name or field name
}

// ParseSchemaRef accepts "trait:due" or "field:project.status".
func ParseSchemaRef(s string) (SchemaRef, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return SchemaRef{}, fmt.Errorf("schema is empty")
	}
	kind, rest, ok := strings.Cut(s, ":")
	if !ok {
		return SchemaRef{}, fmt.Errorf("schema %q must be trait:<name> or field:<type>.<field>", s)
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	rest = strings.TrimSpace(rest)
	switch kind {
	case SchemaTrait:
		if rest == "" || !validFieldName(rest) {
			return SchemaRef{}, fmt.Errorf("schema %q: trait name is required", s)
		}
		if strings.Contains(rest, ".") {
			return SchemaRef{}, fmt.Errorf("schema %q: trait names cannot contain '.'", s)
		}
		return SchemaRef{Kind: SchemaTrait, Name: rest}, nil
	case SchemaField:
		typ, field, ok := strings.Cut(rest, ".")
		typ = strings.TrimSpace(typ)
		field = strings.TrimSpace(field)
		if !ok || typ == "" || field == "" || !validFieldName(typ) || !validFieldName(field) {
			return SchemaRef{}, fmt.Errorf("schema %q must be field:<type>.<field>", s)
		}
		if strings.Count(rest, ".") != 1 {
			return SchemaRef{}, fmt.Errorf("schema %q must be field:<type>.<field>", s)
		}
		return SchemaRef{Kind: SchemaField, Type: typ, Name: field}, nil
	default:
		return SchemaRef{}, fmt.Errorf("schema %q must be trait:<name> or field:<type>.<field>", s)
	}
}

func (r SchemaRef) String() string {
	if r.Kind == SchemaField {
		return SchemaField + ":" + r.Type + "." + r.Name
	}
	return r.Kind + ":" + r.Name
}

func (in ActionInput) RequiredOrDefault() bool {
	if in.Required != nil {
		return *in.Required
	}
	return true
}

func (in ActionInput) PromptLabel() string {
	if s := strings.TrimSpace(in.Prompt); s != "" {
		return s
	}
	if s := strings.TrimSpace(in.Name); s != "" {
		return s
	}
	return "value"
}

func (in ActionInput) inputNames() map[string]bool {
	return map[string]bool{in.Name: true}
}

func normalizeInput(in ActionInput, i int) (ActionInput, []Issue) {
	var issues []Issue
	prefix := fmt.Sprintf("inputs[%d]", i)
	in.Name = strings.TrimSpace(in.Name)
	in.Kind = strings.ToLower(strings.TrimSpace(in.Kind))
	in.Schema = strings.TrimSpace(in.Schema)
	in.Prompt = strings.TrimSpace(in.Prompt)
	in.Default = strings.TrimSpace(in.Default)
	in.Format = strings.TrimSpace(in.Format)
	in.Query = strings.TrimSpace(in.Query)
	opts := make([]string, 0, len(in.Options))
	for _, o := range in.Options {
		o = strings.TrimSpace(o)
		if o != "" {
			opts = append(opts, o)
		}
	}
	in.Options = opts

	if in.Name == "" {
		issues = append(issues, Issue{Message: prefix + ": name is required"})
	} else if !validFieldName(in.Name) {
		issues = append(issues, Issue{Message: fmt.Sprintf("%s: invalid input name %q", prefix, in.Name)})
	}

	hasKind := in.Kind != ""
	hasSchema := in.Schema != ""
	switch {
	case hasKind && hasSchema:
		issues = append(issues, Issue{Message: prefix + ": set exactly one of kind or schema"})
	case !hasKind && !hasSchema:
		issues = append(issues, Issue{Message: prefix + ": set exactly one of kind or schema"})
	}
	if hasKind {
		switch in.Kind {
		case InputKindText, InputKindDate, InputKindChoice, InputKindRef:
		default:
			issues = append(issues, Issue{Message: fmt.Sprintf("%s: unknown kind %q (text, date, choice, ref)", prefix, in.Kind)})
		}
		if in.Kind == InputKindChoice && len(in.Options) == 0 {
			issues = append(issues, Issue{Message: prefix + ": choice requires options"})
		}
		if in.Kind != InputKindChoice && len(in.Options) > 0 {
			issues = append(issues, Issue{Message: prefix + ": options is only valid for kind = \"choice\""})
		}
		if in.Kind == InputKindRef && in.Query == "" {
			issues = append(issues, Issue{Message: prefix + ": ref requires query (a saved query name)"})
		}
		if in.Kind != InputKindRef && in.Query != "" {
			issues = append(issues, Issue{Message: prefix + ": query is only valid for kind = \"ref\""})
		}
		if in.Kind != InputKindDate && in.Format != "" {
			issues = append(issues, Issue{Message: prefix + ": format is only valid for kind = \"date\""})
		}
	}
	if hasSchema {
		if _, err := ParseSchemaRef(in.Schema); err != nil {
			issues = append(issues, Issue{Message: prefix + ": " + err.Error()})
		}
		if len(in.Options) > 0 {
			issues = append(issues, Issue{Message: prefix + ": options is only valid for kind = \"choice\" (schema enums use the schema values)"})
		}
		if in.Query != "" {
			issues = append(issues, Issue{Message: prefix + ": query is only valid for kind = \"ref\""})
		}
	}
	if in.Default != "" {
		if err := ValidateTemplate(in.Default); err != nil {
			issues = append(issues, Issue{Message: prefix + ": default: " + err.Error()})
		}
	}
	return in, issues
}

func normalizeInputs(in []ActionInput) ([]ActionInput, []Issue) {
	if len(in) == 0 {
		return nil, nil
	}
	out := make([]ActionInput, 0, len(in))
	var issues []Issue
	seen := map[string]int{}
	for i, raw := range in {
		n, errs := normalizeInput(raw, i)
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
		if prev, ok := seen[n.Name]; ok {
			issues = append(issues, Issue{
				Message: fmt.Sprintf("inputs[%d]: duplicate name %q (also inputs[%d])", i, n.Name, prev),
			})
			continue
		}
		seen[n.Name] = i
		out = append(out, n)
	}
	return out, issues
}

func (a Action) inputNameSet() map[string]bool {
	if len(a.Inputs) == 0 {
		return nil
	}
	out := make(map[string]bool, len(a.Inputs))
	for _, in := range a.Inputs {
		if in.Name != "" {
			out[in.Name] = true
		}
	}
	return out
}

func (a Action) HasInputs() bool {
	return len(a.Inputs) > 0
}

// LookupSchemaField resolves a schema binding against GET /v1/schema.
func LookupSchemaField(schema api.Schema, ref SchemaRef) (api.FieldSchema, error) {
	switch ref.Kind {
	case SchemaTrait:
		ts, ok := schema.Traits[ref.Name]
		if !ok {
			return api.FieldSchema{}, fmt.Errorf("unknown trait %q", ref.Name)
		}
		return ts.AsField(), nil
	case SchemaField:
		typ, ok := schema.Types[ref.Type]
		if !ok {
			return api.FieldSchema{}, fmt.Errorf("unknown type %q", ref.Type)
		}
		fs, ok := typ.Fields[ref.Name]
		if !ok {
			return api.FieldSchema{}, fmt.Errorf("unknown field %q on type %q", ref.Name, ref.Type)
		}
		return fs, nil
	default:
		return api.FieldSchema{}, fmt.Errorf("unknown schema kind %q", ref.Kind)
	}
}

// WidgetForType maps a Raven field/trait type spec to a widget. Arrays other
// than ref[] fall back to text (comma-separated) with type validation.
func WidgetForType(typeSpec string) string {
	base, array := api.ParseFieldType(typeSpec)
	base = strings.ToLower(strings.TrimSpace(base))
	if base == "" {
		return WidgetNone
	}
	if array {
		if base == "ref" {
			return WidgetRef
		}
		return WidgetText
	}
	switch base {
	case "date", "datetime":
		return WidgetDate
	case "enum":
		return WidgetChoice
	case "bool", "boolean":
		return WidgetBool
	case "ref":
		return WidgetRef
	case "number":
		return WidgetNumber
	default:
		return WidgetText
	}
}

// ResolvedInput is an ActionInput plus the widget and schema field used at
// collect time. Schema type, not data, chooses the widget.
type ResolvedInput struct {
	Input    ActionInput
	Field    api.FieldSchema
	Widget   string
	Required bool
	Skip     bool
}

// ResolveInput binds kind or schema. schema may be empty for kind-only inputs.
func ResolveInput(in ActionInput, schema api.Schema) (ResolvedInput, error) {
	out := ResolvedInput{Input: in, Required: in.RequiredOrDefault()}
	switch {
	case in.Schema != "":
		ref, err := ParseSchemaRef(in.Schema)
		if err != nil {
			return out, err
		}
		fs, err := LookupSchemaField(schema, ref)
		if err != nil {
			return out, err
		}
		out.Field = fs
		out.Widget = WidgetForType(fs.Type)
		if in.Required == nil {
			if ref.Kind == SchemaTrait {
				out.Required = out.Widget != WidgetNone
			} else {
				out.Required = fs.Required
			}
		}
		out.Skip = out.Widget == WidgetNone
		if in.Format != "" {
			out.Field.Type = fs.Type
		}
		return out, nil
	case in.Kind != "":
		switch in.Kind {
		case InputKindText:
			out.Widget = WidgetText
			out.Field = api.FieldSchema{Type: "string"}
		case InputKindDate:
			out.Widget = WidgetDate
			out.Field = api.FieldSchema{Type: "date"}
		case InputKindChoice:
			out.Widget = WidgetChoice
			out.Field = api.FieldSchema{Type: "enum", Values: append([]string(nil), in.Options...)}
		case InputKindRef:
			out.Widget = WidgetRef
			out.Field = api.FieldSchema{Type: "ref"}
		default:
			return out, fmt.Errorf("unknown kind %q", in.Kind)
		}
		return out, nil
	default:
		return out, fmt.Errorf("set exactly one of kind or schema")
	}
}

func (in ActionInput) schemaDefault(schema api.Schema) string {
	if in.Schema == "" {
		return ""
	}
	ref, err := ParseSchemaRef(in.Schema)
	if err != nil {
		return ""
	}
	fs, err := LookupSchemaField(schema, ref)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(fs.Default)
}

// ResolveDefault renders the input default from the cursor row. An explicit
// input default wins over the schema default. "today" is left as a literal
// for the date parser.
func (in ActionInput) ResolveDefault(row Row, schema api.Schema) (string, error) {
	raw := in.Default
	if raw == "" {
		raw = in.schemaDefault(schema)
	}
	if raw == "" {
		return "", nil
	}
	return RenderTemplate(raw, row)
}

// ValidateEntered checks a collected value against the declared kind or schema
// type. Dates are parsed (ISO / relative) and formatted. now is today.
func ValidateEntered(in ActionInput, raw string, schema api.Schema, now time.Time) (string, error) {
	res, err := ResolveInput(in, schema)
	if err != nil {
		return "", err
	}
	if res.Skip {
		return "", nil
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		if res.Required {
			return "", fmt.Errorf("%s is required", in.PromptLabel())
		}
		return "", nil
	}
	switch res.Widget {
	case WidgetDate:
		t, err := dateparse.Parse(s, now)
		if err != nil {
			return "", err
		}
		layout := in.Format
		if layout == "" {
			layout = dateparse.ISO
		}
		return dateparse.Format(t, layout), nil
	case WidgetChoice:
		vals := res.Field.Values
		if len(vals) == 0 {
			vals = in.Options
		}
		for _, v := range vals {
			if s == v {
				return s, nil
			}
		}
		return "", fmt.Errorf("%q is not one of %s", s, strings.Join(vals, ", "))
	case WidgetBool:
		b, err := parseBoolStrict(s)
		if err != nil {
			return "", err
		}
		if b {
			return "true", nil
		}
		return "false", nil
	case WidgetNumber:
		if _, err := api.CoerceFieldValue("number", s); err != nil {
			return "", err
		}
		return s, nil
	case WidgetRef:
		base, array := api.ParseFieldType(res.Field.Type)
		_ = base
		if array {
			parts := splitCommaArgs(s)
			if res.Required && len(parts) == 0 {
				return "", fmt.Errorf("%s is required", in.PromptLabel())
			}
			return strings.Join(parts, ","), nil
		}
		return s, nil
	default:
		base, _ := api.ParseFieldType(res.Field.Type)
		switch strings.ToLower(base) {
		case "url":
			if !looksLikeURL(s) {
				return "", fmt.Errorf("invalid url %q", s)
			}
		case "number":
			if _, err := api.CoerceFieldValue("number", s); err != nil {
				return "", err
			}
		case "bool", "boolean":
			if _, err := parseBoolStrict(s); err != nil {
				return "", err
			}
		}
		return s, nil
	}
}

func parseBoolStrict(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "1":
		return true, nil
	case "false", "no", "0":
		return false, nil
	}
	return false, fmt.Errorf("invalid bool %q", s)
}

func looksLikeURL(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://")
}

func actionSchemaIssues(name string, v View, schema api.Schema) []Issue {
	if len(v.Actions) == 0 {
		return nil
	}
	var out []Issue
	for i, a := range v.Actions {
		for j, in := range a.Inputs {
			if strings.TrimSpace(in.Schema) == "" {
				continue
			}
			ref, err := ParseSchemaRef(in.Schema)
			if err != nil {
				continue
			}
			if _, err := LookupSchemaField(schema, ref); err != nil {
				out = append(out, Issue{
					Level:   IssueWarning,
					Message: fmt.Sprintf("views.%s: actions[%d]: inputs[%d]: %s", name, i, j, err.Error()),
				})
			}
		}
	}
	return out
}
