package api

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestFormatErrorTraitExistsAndInvalidLine(t *testing.T) {
	exists := &ErrorInfo{
		Code:       "TRAIT_EXISTS",
		Message:    "trait '@due' already exists",
		Suggestion: "Update an existing trait by ID instead of adding a duplicate",
		Details:    json.RawMessage(`{"existing_trait_ids":["notes/a.md:trait:2","notes/a.md:trait:5"]}`),
	}
	got := FormatError(exists)
	if !strings.Contains(got, "TRAIT_EXISTS") || !strings.Contains(got, "notes/a.md:trait:2") || !strings.Contains(got, "notes/a.md:trait:5") {
		t.Fatalf("TRAIT_EXISTS %q", got)
	}

	line := &ErrorInfo{
		Code:       "INVALID_LINE",
		Message:    "line 3 is a heading",
		Suggestion: "Set traits below the heading with a section ref, or choose a non-heading line",
		Details:    json.RawMessage(`{"reason":"heading","line":3,"file":"notes/a.md"}`),
	}
	got = FormatError(line)
	if !strings.Contains(got, "INVALID_LINE") || !strings.Contains(got, "heading") {
		t.Fatalf("INVALID_LINE %q", got)
	}

	blank := &ErrorInfo{
		Code:    "INVALID_LINE",
		Details: json.RawMessage(`{"reason":"blank"}`),
	}
	got = FormatError(blank)
	if !strings.Contains(got, "INVALID_LINE") || !strings.Contains(got, "blank") {
		t.Fatalf("blank %q", got)
	}

	plain := errors.New("connection refused")
	if FormatError(plain) != "connection refused" {
		t.Fatalf("passthrough %q", FormatError(plain))
	}
}
