package math

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/js"
	"golang.org/x/net/html"
)

func render(t *testing.T, node *html.Node) string {
	t.Helper()
	var markup strings.Builder
	if err := html.Render(&markup, node); err != nil {
		t.Fatal(err)
	}
	return markup.String()
}

func TestFormulas(t *testing.T) {
	cases := map[string]struct {
		formula *FormulaComponent
		want    string
	}{
		"inline":   {Formula(`a^2`), `<span data-math="inline">a^2</span>`},
		"equation": {Equation(`\frac{1}{2}`), `<div data-math="block">\frac{1}{2}</div>`},
		"label":    {Formula(`x`).Label("x"), `<span data-math="inline" aria-label="x">x</span>`},
	}
	for name, test := range cases {
		if got := render(t, test.formula.Element().GetNode()); got != test.want {
			t.Errorf("%s: got %s, want %s", name, got, test.want)
		}
	}
}

func TestPageLoadsKatexOnlyWhenUsed(t *testing.T) {
	loaded = Version
	plain := element.Div(element.P(element.Text("no maths"))).Element().GetNode()
	if css := mathPage(theme.Default, plain); css != "" || strings.Contains(render(t, plain), "katex") {
		t.Error("a page without formulas loads KaTeX")
	}
	page := element.Div(Formula(`x`)).Element().GetNode()
	css := mathPage(theme.Default, page)
	markup := render(t, page)
	for _, want := range []string{"katex@" + Version + "/dist/katex.min.css", "katex@" + Version + "/dist/katex.min.js", "data-math-typeset"} {
		if !strings.Contains(markup, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if !strings.Contains(css, "@layer gomix.recipes") {
		t.Error("formulas get no stylesheet")
	}
}

func TestReleases(t *testing.T) {
	if release(nil) != Version || release([]string{"0.16.0"}) != "0.16.0" {
		t.Error("release does not default to Version")
	}
}

func TestTypesetScriptParses(t *testing.T) {
	if _, err := js.Parse(parse.NewInputString(typesetScript), js.Options{}); err != nil {
		t.Fatal(err)
	}
}
