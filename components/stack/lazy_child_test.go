package stack

import (
	"strings"
	"testing"
)

// freshChild builds a new element around the same content on every call,
// as Portal and the formatting components do.
type freshChild struct {
	content *HtmlElement
}

func (child freshChild) Element() *HtmlElement {
	return Div(child.content).Element()
}

// A child that builds its element on each call is asked once, so its
// content is attached once.
func TestStackAsksEachChildOnce(t *testing.T) {
	html := Root(freshChild{content: Span(Text("Moved")).Element()}).Element().Render()
	if strings.Count(html, "Moved") != 1 {
		t.Errorf("content rendered %d times:\n%s", strings.Count(html, "Moved"), html)
	}
}
