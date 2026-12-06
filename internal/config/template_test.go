package config

import "testing"

func TestValidateTemplate(t *testing.T) {
	ok := []string{
		"",
		"plain",
		"{{id}}",
		"{{ path }}",
		"trait:todo refs:{{id}} .value=={{value}}",
		"{{fields.status}}",
		"{{fields.due_date}}",
	}
	for _, s := range ok {
		if err := ValidateTemplate(s); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
	}
	bad := []string{"{{nope}}", "{{fields.}}", "{{#if id}}", "{{fields.1bad}}", "{{id.extra}}"}
	for _, s := range bad {
		if err := ValidateTemplate(s); err == nil {
			t.Fatalf("%q: expected error", s)
		}
	}
}

func TestRenderTemplate(t *testing.T) {
	row := Row{
		ID:    "items/a",
		Path:  "items/a.md",
		Line:  4,
		Type:  "item",
		Value: "false",
		Fields: map[string]any{
			"state": "open",
			"count": 2,
		},
		Inputs: map[string]string{"date": "2026-12-10"},
	}
	got, err := RenderTemplate("{{id}} {{path}}:{{line}} {{type}}={{value}} {{fields.state}} {{fields.count}} {{fields.missing}}", row)
	if err != nil {
		t.Fatal(err)
	}
	want := "items/a items/a.md:4 item=false open 2 "
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if _, err := RenderTemplate("{{nope}}", row); err == nil {
		t.Fatal("expected unknown var")
	}
	got, err = RenderTemplate("@due({{input.date}})", row)
	if err != nil {
		t.Fatal(err)
	}
	if got != "@due(2026-12-10)" {
		t.Fatalf("got %q", got)
	}
	if _, err := RenderTemplate("{{input.missing}}", row); err == nil {
		t.Fatal("expected unknown input")
	}
}

func TestValidateTemplateInputs(t *testing.T) {
	allowed := map[string]bool{"date": true}
	if err := ValidateTemplateInputs("{{input.date}} {{id}}", allowed); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTemplateInputs("{{input.other}}", allowed); err == nil {
		t.Fatal("expected unknown input")
	}
	if err := ValidateTemplate("{{input.date}}"); err == nil {
		t.Fatal("input names require a declared inputs list")
	}
}
