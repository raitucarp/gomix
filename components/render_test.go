package components

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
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

func TestRenderAddsAFragmentsClassToItsChildren(t *testing.T) {
	fragment := element.Fragment(element.Span(element.Text("one")).Element().Class("own"), element.Span(element.Text("two")))
	fragment.Element().AddAttribute("class", "from-fragment")
	fragment.Element().AddAttribute("style", "margin:0")
	child := element.Span(element.Text("three")).Element()
	child.AddAttribute("style", "color:red;")
	fragment.Children(child)
	got := Render(Component(element.Div(fragment)))

	want := `<div><span class="own from-fragment" style="margin:0">one</span><span class="from-fragment" style="margin:0">two</span><span style="color:red;margin:0" class="from-fragment">three</span></div>`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestRenderReplacesSiblingFragments(t *testing.T) {
	got := Render(Component(element.Div(
		element.Fragment(element.Span(element.Text("one"))),
		element.Fragment(element.Span(element.Text("two"))),
		element.Fragment(element.Span(element.Text("three"))),
	)))
	if want := "<div><span>one</span><span>two</span><span>three</span></div>"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestExtractCSSOfAFragmentReachesItsChildren(t *testing.T) {
	fragment := element.Fragment(element.Span(element.Text("one")).Element().Style(styles.CSSProperty("color", "red")))
	fragment.Element().Style(styles.CSSProperty("margin", "3px"))
	page := Component(element.Div(fragment))
	css := ExtractCSS(page)
	got := Render(page)

	if strings.Count(got, "class=") != 1 {
		t.Fatalf("want the span to keep a single class attribute:\n%s", got)
	}
	for _, rule := range []string{"color:red", "margin:3px"} {
		start := strings.Index(css, rule)
		if start < 0 {
			t.Fatalf("css lacks %s:\n%s", rule, css)
		}
		selector := css[strings.LastIndex(css[:start], ".")+1 : strings.LastIndex(css[:start], "{")]
		if !strings.Contains(got, selector) {
			t.Errorf("the span lacks class %s of rule %s:\n%s", selector, rule, got)
		}
	}
}
