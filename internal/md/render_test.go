package md

import (
	"strings"
	"testing"

	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestRenderFallbackOrANSI(t *testing.T) {
	out := Render("# Hello", 40)
	if out == "" {
		t.Fatal("empty")
	}
}

func TestRenderNarrow(t *testing.T) {
	out := Render("hi", 5)
	if out == "" {
		t.Fatal("empty")
	}
}

func TestRenderStripsOSCFromInput(t *testing.T) {
	out := Render("hi\x1b]0;pwned\x07 there", 40)
	if strings.Contains(out, "\x1b]") || strings.Contains(out, "pwned") && strings.Contains(out, "\x07") {
		t.Fatalf("osc leaked: %q", out)
	}
	if strings.Contains(out, "\x1b]0;") {
		t.Fatalf("osc leaked: %q", out)
	}
}

func TestMarkdownStyleFollowsBackground(t *testing.T) {
	dark := markdownStyle(true)
	light := markdownStyle(false)
	if dark.Document.Color == nil || *dark.Document.Color != *styles.DarkStyleConfig.Document.Color {
		t.Fatalf("dark document color %v", dark.Document.Color)
	}
	if light.Document.Color == nil || *light.Document.Color != "234" {
		t.Fatalf("light document should use dark ink, got %v", light.Document.Color)
	}
	if *light.Document.Color == *dark.Document.Color {
		t.Fatal("light and dark document ink should differ")
	}
	if light.CodeBlock.Chroma == nil || light.CodeBlock.Chroma.Background.BackgroundColor == nil {
		t.Fatal("light chroma background")
	}
	if got := *light.CodeBlock.Chroma.Background.BackgroundColor; !strings.EqualFold(got, "#f4f4f5") {
		t.Fatalf("light chroma bg %s (dark-on-dark would wash out)", got)
	}
}

func TestRenderFillsWrapWidth(t *testing.T) {
	para := strings.Repeat("word ", 80)
	const wrap = 40
	out := Render(para, wrap)
	maxW := 0
	for _, line := range strings.Split(ansi.Strip(out), "\n") {
		line = strings.TrimRight(line, " ")
		if line == "" {
			continue
		}
		if w := lipgloss.Width(line); w > maxW {
			maxW = w
		}
	}
	if maxW < wrap*9/10 {
		t.Fatalf("wrapped to %d, want at least 90%% of %d:\n%s", maxW, wrap, ansi.Strip(out))
	}
}

func TestRenderStripsDocumentMargin(t *testing.T) {
	s := markdownStyle(true)
	if s.Document.Margin == nil || *s.Document.Margin != 0 {
		t.Fatalf("document margin %v", s.Document.Margin)
	}
	if s.Document.BlockPrefix != "" || s.Document.BlockSuffix != "" {
		t.Fatalf("document block affix %q / %q", s.Document.BlockPrefix, s.Document.BlockSuffix)
	}
}

func TestRenderLightAndDarkDiffer(t *testing.T) {
	src := "# Hello\n\nSome **text** and `code`.\n"
	light := renderStyled(src, 40, false)
	dark := renderStyled(src, 40, true)
	if light == "" || dark == "" {
		t.Fatal("empty")
	}
	if light == dark {
		t.Fatal("light and dark markdown styles produced identical ANSI")
	}
}
