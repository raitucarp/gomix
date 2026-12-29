package components

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

func TestRenderKeepsRichSelectContent(t *testing.T) {
	picker := element.Select(
		element.Button(element.Text("Pick a fruit")),
		element.Option(element.Span(element.Text("🍎")), element.Text("Apple")).Value("apple"),
	)
	got := Render(Component(element.Div(picker)))
	for _, want := range []string{"<button>Pick a fruit</button>", "<option value=\"apple\"><span>🍎</span>Apple</option>"} {
		if !strings.Contains(got, want) {
			t.Errorf("render lacks %q:\n%s", want, got)
		}
	}
}

func TestRenderReplacesFragmentsWithTheirChildren(t *testing.T) {
	fragment := element.Fragment(element.Span(element.Text("one")), element.Span(element.Text("two")))
	fragment.Element().AddAttribute("data-from", "fragment")
	got := Render(Component(element.Div(fragment)))

	want := `<div><span data-from="fragment">one</span><span data-from="fragment">two</span></div>`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestRenderOfAFragmentRendersItsChildren(t *testing.T) {
	got := Render(Component(element.Fragment(element.Span(element.Text("one")), element.Text("and"), element.Span(element.Text("two")))))
	if want := "<span>one</span>and<span>two</span>"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRenderLeavesOutEverySlot(t *testing.T) {
	slot := func() element.IsElement {
		return element.CreateElementByNode(&html.Node{Type: html.ElementNode, Data: "slot"})
	}
	got := Render(Component(element.Div(slot(), slot(), element.Span(element.Text("kept")), slot())))
	if want := "<div><span>kept</span></div>"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
