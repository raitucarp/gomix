package components

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

func TestPageAssets(t *testing.T) {
	paragraph := element.P(element.Text("x")).Element()
	paragraph.AddAttributeBool("data-used")
	root := element.Div(paragraph).Element().GetNode()
	if !Uses(root, "data-used") || Uses(root, "data-other") {
		t.Fatal("Uses does not find the attribute only where it is")
	}
	AppendToPage(root, element.Script().Src("/end.js"))
	PrependToPage(root, element.Script().Src("/first.js"), element.Script().Src("/second.js"))
	var markup strings.Builder
	if err := html.Render(&markup, root); err != nil {
		t.Fatal(err)
	}
	got := markup.String()
	first, second, text, end := strings.Index(got, "/first.js"), strings.Index(got, "/second.js"), strings.Index(got, "<p"), strings.Index(got, "/end.js")
	if !(first < second && second < text && text < end) {
		t.Errorf("elements not in order: %s", got)
	}
}
