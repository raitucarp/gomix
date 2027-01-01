package stack

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

// freshChild builds a new element around the same content on every call,
// as Portal and the formatting components do.
type freshChild struct {
	content *element.HtmlElement
}

func (child freshChild) Element() *element.HtmlElement {
	return element.Div(child.content).Element()
}

// A child that builds its element on each call is asked once, so its
// content is attached once.
func TestStackAsksEachChildOnce(t *testing.T) {
	html := Root(freshChild{content: element.Span(element.Text("Moved")).Element()}).Element().Render()
	if strings.Count(html, "Moved") != 1 {
		t.Errorf("content rendered %d times:\n%s", strings.Count(html, "Moved"), html)
	}
}
