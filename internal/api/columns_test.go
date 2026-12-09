package api

import "testing"

func TestCanonicalColumnAliases(t *testing.T) {
	pairs := [][2]string{
		{"title", ColTitle},
		{"content", ColTitle},
		{"trait", ColTrait},
		{"trait_type", ColTrait},
		{"path", ColPath},
		{"file_path", ColPath},
		{"due", "due"},
	}
	for _, p := range pairs {
		if got := CanonicalColumn(p[0]); got != p[1] {
			t.Fatalf("%q -> %q want %q", p[0], got, p[1])
		}
	}
	if !IsReservedColumn("trait") || !IsReservedColumn("content") || IsReservedColumn("due") {
		t.Fatal("reserved set")
	}
}

func TestApplyHideTraitAliases(t *testing.T) {
	cols := []string{"content", "trait_type", "value", "source"}
	got := ApplyHide(cols, []string{"trait", "value"})
	if len(got) != 2 || got[0] != "content" || got[1] != "source" {
		t.Fatalf("%v", got)
	}
}

func TestApplyHideKeepsOneColumn(t *testing.T) {
	got := ApplyHide([]string{"content"}, []string{"content"})
	if len(got) != 1 || got[0] != "content" {
		t.Fatalf("%v", got)
	}
}
