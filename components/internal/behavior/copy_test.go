package behavior

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestDetachedCopyCopiesDeeplyWithoutIdentifiers(t *testing.T) {
	inner := element.Span(element.Text("Acme")).Element()
	inner.Id("logo")
	original := element.Div(inner).Element()
	original.AddAttribute("class", "logo")

	copied := DetachedCopy(original)
	if got, want := copied.Render(), `<div class="logo"><span>Acme</span></div>`; got != want {
		t.Errorf("copy = %s, want %s", got, want)
	}
	copied.AddAttribute("data-clone", "")
	if original.GetAttribute("data-clone") != "" || original.GetNode().FirstChild.Attr[0].Key != "id" {
		t.Errorf("changing the copy changed the original: %s", original.Render())
	}
	if copied.GetNode().Parent != nil || original.GetNode().FirstChild.Parent != original.GetNode() {
		t.Error("the copy is attached to a tree")
	}
}
