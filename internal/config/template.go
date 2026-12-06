package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var templateVar = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

// ValidateTemplate reports unknown template variables. Values only: no
// conditionals or loops. Allowed: id, path, line, type, value, fields.<name>.
func ValidateTemplate(s string) error {
	return ValidateTemplateInputs(s, nil)
}

// ValidateTemplateInputs is ValidateTemplate plus {{input.<name>}} for names
// in allowed. Unknown input names are an error.
func ValidateTemplateInputs(s string, allowed map[string]bool) error {
	for _, name := range templateNames(s) {
		if validTemplateName(name) {
			continue
		}
		if in, ok := inputTemplateName(name); ok {
			if allowed == nil {
				return fmt.Errorf("unknown template variable {{%s}}", name)
			}
			if !allowed[in] {
				return fmt.Errorf("unknown template variable {{%s}}", name)
			}
			continue
		}
		return fmt.Errorf("unknown template variable {{%s}}", name)
	}
	return nil
}

func templateNames(s string) []string {
	matches := templateVar.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

func validTemplateName(name string) bool {
	switch name {
	case "id", "path", "line", "type", "value":
		return true
	}
	if strings.HasPrefix(name, "fields.") {
		field := strings.TrimPrefix(name, "fields.")
		return validFieldName(field)
	}
	return false
}

func inputTemplateName(name string) (string, bool) {
	if !strings.HasPrefix(name, "input.") {
		return "", false
	}
	field := strings.TrimPrefix(name, "input.")
	if !validFieldName(field) {
		return "", false
	}
	return field, true
}

func validFieldName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_' {
				continue
			}
			return false
		}
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// RenderTemplate substitutes {{id}}, {{path}}, {{line}}, {{type}}, {{value}},
// {{fields.<name>}}, and {{input.<name>}} from row. Unknown variables are an error.
func RenderTemplate(s string, row Row) (string, error) {
	var first error
	out := templateVar.ReplaceAllStringFunc(s, func(match string) string {
		name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(match, "{{"), "}}"))
		val, err := row.lookup(name)
		if err != nil && first == nil {
			first = err
			return ""
		}
		return val
	})
	if first != nil {
		return "", first
	}
	return out, nil
}

func (r Row) lookup(name string) (string, error) {
	switch name {
	case "id":
		return r.ID, nil
	case "path":
		return r.Path, nil
	case "line":
		if r.Line <= 0 {
			return "", nil
		}
		return strconv.Itoa(r.Line), nil
	case "type":
		return r.Type, nil
	case "value":
		return r.Value, nil
	}
	if strings.HasPrefix(name, "fields.") {
		field := strings.TrimPrefix(name, "fields.")
		if !validFieldName(field) {
			return "", fmt.Errorf("unknown template variable {{%s}}", name)
		}
		if r.Fields == nil {
			return "", nil
		}
		return argString(r.Fields[field]), nil
	}
	if in, ok := inputTemplateName(name); ok {
		if r.Inputs == nil {
			return "", fmt.Errorf("unknown template variable {{%s}}", name)
		}
		if _, exists := r.Inputs[in]; !exists {
			return "", fmt.Errorf("unknown template variable {{%s}}", name)
		}
		return r.Inputs[in], nil
	}
	return "", fmt.Errorf("unknown template variable {{%s}}", name)
}
