package grid

import (
	"strings"
	"testing"
)

func TestInlineRendersASpanAParagraphCanHold(t *testing.T) {
	html := Root(Text("guide")).Inline().Element().Render()
	if !strings.HasPrefix(html, "<span") || !strings.HasSuffix(html, "</span>") {
		t.Errorf("inline grid should be a span, got %s", html)
	}
}

func TestBlockRendersADiv(t *testing.T) {
	if html := Root(Text("guide")).Element().Render(); !strings.HasPrefix(html, "<div") {
		t.Errorf("grid should be a div unless inline, got %s", html)
	}
}
