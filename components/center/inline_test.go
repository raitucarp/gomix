package center

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestInlineRendersASpanAParagraphCanHold(t *testing.T) {
	html := Root(element.Text("guide")).Inline().Element().Render()
	if !strings.HasPrefix(html, "<span") || !strings.HasSuffix(html, "</span>") {
		t.Errorf("inline center should be a span, got %s", html)
	}
}

func TestBlockRendersADiv(t *testing.T) {
	if html := Root(element.Text("guide")).Element().Render(); !strings.HasPrefix(html, "<div") {
		t.Errorf("center should be a div unless inline, got %s", html)
	}
}
