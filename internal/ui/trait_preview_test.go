package ui

import (
	"strings"
	"testing"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/frontmatter"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestTraitPreviewHighlightAndWidth(t *testing.T) {
	enableColorProfile(t)
	for _, sz := range []struct {
		name string
		w, h int
	}{
		{"80x24", 80, 24},
		{"120x40", 120, 40},
	} {
		t.Run(sz.name, func(t *testing.T) {
			m := traitPreviewModel(t, sz.w, sz.h)
			pw := m.previewPaneWidth()
			if pw < 20 {
				t.Fatalf("preview pane hidden at %s: %d", sz.name, pw)
			}
			out := m.viewPreview(pw, max(12, sz.h-4))
			plain := ansi.Strip(out)
			if !strings.Contains(plain, "Ship it") {
				t.Fatalf("preview missing trait text:\n%s", plain)
			}
			marked := markedPreviewLines(out)
			if len(marked) == 0 {
				t.Fatalf("no highlighted lines:\n%s", plain)
			}
			joined := strings.Join(marked, "\n")
			if !strings.Contains(joined, "Ship it") && !strings.Contains(joined, "Ship") {
				t.Fatalf("highlight missed trait text:\n%s\nfull:\n%s", joined, plain)
			}
			foundBG := false
			for _, line := range marked {
				if strings.Contains(ansi.Strip(line), "Ship") && sgrHasBackgroundAt(line, "Ship") {
					foundBG = true
					break
				}
			}
			if !foundBG {
				t.Fatalf("highlight background missed trait text:\n%s\nfull:\n%s", joined, plain)
			}
			if strings.Contains(joined, "short item") || strings.Contains(joined, "another item") {
				t.Fatalf("highlight leaked to neighboring items:\n%s\nfull:\n%s", joined, plain)
			}
			inner := pw - 2
			maxW := 0
			for _, line := range strings.Split(plain, "\n") {
				trim := strings.Trim(line, "│")
				trim = strings.TrimRight(trim, " ")
				if strings.HasPrefix(strings.TrimSpace(trim), "─") || strings.Contains(trim, "preview") {
					continue
				}
				if w := lipgloss.Width(trim); w > maxW {
					maxW = w
				}
			}
			if float64(maxW) < 0.9*float64(inner) {
				t.Fatalf("preview content width %d < 90%% of inner %d:\n%s", maxW, inner, plain)
			}
		})
	}
}

func traitPreviewModel(t *testing.T, w, h int) Model {
	t.Helper()
	content := traitPreviewNote()
	line := sourceLineContaining(t, content, "Ship it @priority(high)")
	m := loadBrowse(t)
	m.width, m.height = w, h
	m.pollInterval = 0
	m.previewOn = true
	m.recomputeRegions()
	p := m.p()
	p.listFields = nil
	p.spec.Fields = nil
	p.queryKind = "trait"
	p.objects = []api.Object{{
		ID: "projects/raven.md:trait:0", Kind: "trait", Title: "Ship it @priority(high)",
		Type: "priority",
		Fields: map[string]any{
			"content": "Ship it @priority(high)", "trait_type": "priority", "value": "high",
		},
		FilePath: "projects/raven.md", Line: line, ObjectID: "projects/raven",
	}}
	p.applyFilterAndGroup(api.TypeSchema{})
	m.scrollNeedle = "Ship it"
	m.previewLine = line
	m.setPreview(&api.ReadResult{
		ObjectID: "projects/raven",
		Path:     "projects/raven.md",
		Content:  content,
	})
	return m
}

func traitPreviewNote() string {
	var b strings.Builder
	b.WriteString("---\nname: Raven\n---\n\n")
	b.WriteString("This paragraph is long enough that Glamour must wrap it across the full preview pane width instead of leaving a narrow column of text beside dead space. ")
	b.WriteString(strings.Repeat("word ", 60))
	b.WriteString("\n\n")
	b.WriteString("- short item\n")
	b.WriteString("- this is a long list item containing Ship it @priority(high) and extra words so wrapping is guaranteed in a narrow preview\n")
	b.WriteString("- another item\n")
	return b.String()
}

func TestSetPreviewUsesPaneWidth(t *testing.T) {
	m := loadBrowse(t)
	m.width, m.height = 120, 40
	m.previewOn = true
	m.recomputeRegions()
	m.setPreview(&api.ReadResult{
		ObjectID: "projects/a",
		Path:     "projects/a.md",
		Content:  "---\nname: Alpha\n---\n\nHello.\n",
	})
	want := m.previewRenderWidth()
	if m.previewWidth != want {
		t.Fatalf("previewWidth %d want %d (pane %d)", m.previewWidth, want, m.previewPaneWidth())
	}
	if want < 20 {
		t.Fatal("render width too small")
	}
	body := frontmatter.Split(m.preview.Content).Body
	if strings.TrimSpace(body) == "" {
		t.Fatal("empty body")
	}
}
