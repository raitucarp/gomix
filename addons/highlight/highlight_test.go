package highlight

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2/styles"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// render highlights the page under root with chosen settings and returns
// its HTML and CSS.
func render(t *testing.T, root *html.Node, chosen settings) (string, string) {
	t.Helper()
	installed.Lock()
	installed.settings = chosen
	installed.Unlock()
	css := highlightPage(nil, root)
	var out strings.Builder
	if err := html.Render(&out, root); err != nil {
		t.Fatal(err)
	}
	return out.String(), css
}

// parse parses an HTML fragment into a <div>.
func parse(t *testing.T, fragment string) *html.Node {
	t.Helper()
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(fragment), root)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range nodes {
		root.AppendChild(node)
	}
	return root
}

func TestHighlightsABlockThatNamesItsLanguage(t *testing.T) {
	page, css := render(t, parse(t, `<pre><code class="language-go">package main

func main() { println("a < b") }</code></pre>`), defaults())

	for _, want := range []string{
		`<pre class="gomix-syntax"><code class="language-go">`,
		`<span class="gomix-syntax__line"><span class="gomix-syntax__keyword-namespace">package</span> <span class="gomix-syntax__name-other">main</span>` + "\n</span>",
		`<span class="gomix-syntax__literal-string">&#34;a &lt; b&#34;</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q in:\n%s", want, page)
		}
	}
	for _, want := range []string{
		"@layer gomix.recipes{",
		".gomix-syntax{--gomix-syntax-surface:#eff1f5;",
		".gomix-syntax .gomix-syntax__keyword-namespace{color:",
		"@media (prefers-color-scheme: dark){:root:not([data-color-scheme=light]) .gomix-syntax{--gomix-syntax-surface:#1e1e2e;",
		":root[data-color-scheme=dark] .gomix-syntax .gomix-syntax__keyword-namespace{color:",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in:\n%s", want, css)
		}
	}
	if strings.Contains(css, "gomix-syntax__keyword-type") {
		t.Error("CSS for a token type the page does not use")
	}
}

func TestCodeNumbersAndMarksLines(t *testing.T) {
	block := Code("a := 1\nb := 2\nc := 3").LineNumbers().HighlightLines(2)
	page, _ := render(t, block.Element().GetNode(), defaults())

	if !strings.Contains(page, `data-line-numbers=""`) {
		t.Errorf("lines not numbered:\n%s", page)
	}
	if got := strings.Count(page, "data-highlighted"); got != 1 {
		t.Errorf("%d lines marked, want 1:\n%s", got, page)
	}
	if !strings.Contains(page, `<span class="gomix-syntax__line" data-highlighted=""><span class="gomix-syntax__name-other">b</span>`) {
		t.Errorf("line 2 not marked:\n%s", page)
	}
}

func TestLeavesBlocksWithoutALanguageAlone(t *testing.T) {
	page, css := render(t, parse(t, `<pre><code>plain</code></pre><pre>bare</pre>`), defaults())
	if css != "" || strings.Contains(page, "gomix-syntax") {
		t.Errorf("highlighted a block without a language:\n%s\n%s", page, css)
	}
}

func TestShowsAnUnknownLanguageAsPlainLines(t *testing.T) {
	page, _ := render(t, parse(t, `<pre data-language="no-such-language"><code>one
two</code></pre>`), defaults())
	if !strings.Contains(page, `<span class="gomix-syntax__line">one`+"\n"+`</span><span class="gomix-syntax__line">two`) {
		t.Errorf("unknown language not shown as plain lines:\n%s", page)
	}
}

func TestOneStyleForBothModesWritesNoDarkRules(t *testing.T) {
	chosen := defaults()
	Both(StyleDracula)(&chosen)
	_, css := render(t, parse(t, `<pre><code class="language-go">var x = 1</code></pre>`), chosen)
	if strings.Contains(css, "prefers-color-scheme") {
		t.Errorf("dark rules for a single style:\n%s", css)
	}
}

func TestEveryStyleNameIsRegistered(t *testing.T) {
	for _, name := range styleNames {
		if _, ok := styles.Registry[string(name)]; !ok {
			t.Errorf("Chroma has no style %q", name)
		}
	}
}

func TestParseLineRanges(t *testing.T) {
	got := parseLineRanges("3, 5-7,x,9-y,")
	for _, line := range []int{3, 5, 6, 7} {
		if !got[line] {
			t.Errorf("line %d missing", line)
		}
	}
	if len(got) != 4 {
		t.Errorf("got %v, want lines 3 and 5 to 7", got)
	}
}

func TestTabSize(t *testing.T) {
	block := `<pre><code class="language-go">	x := 1</code></pre>`
	if _, css := render(t, parse(t, block), defaults()); !strings.Contains(css, ".gomix-syntax{--gomix-syntax-tab-size:4}") {
		t.Errorf("tabs not four spaces by default:\n%s", css)
	}
	chosen := defaults()
	TabSize(2)(&chosen)
	if _, css := render(t, parse(t, block), chosen); !strings.Contains(css, ".gomix-syntax{--gomix-syntax-tab-size:2}") {
		t.Errorf("TabSize(2) not applied:\n%s", css)
	}
}

// Wrap marks the block so its lines break instead of scrolling sideways.
func TestCodeWraps(t *testing.T) {
	rendered := Code("x := 1").Wrap().Element().Render()
	if !strings.Contains(rendered, "data-wrap") {
		t.Errorf("a wrapped block renders %s, without data-wrap", rendered)
	}
}

// Emphasize sets the first token of each word in bold, and only whole
// tokens.
func TestCodeEmphasizesTheFirstTokenOfAWord(t *testing.T) {
	block := Code("func Render(render Renderer) Render").Emphasize("Render").Element().Render()
	rendered, _ := render(t, parse(t, block), defaults())
	if strings.Count(rendered, `<strong class="gomix-syntax__emphasis">`) != 1 {
		t.Fatalf("one token should be emphasized in %s", rendered)
	}
	if !strings.Contains(rendered, `<strong class="gomix-syntax__emphasis">Render</strong>`) {
		t.Errorf("the declared name is not emphasized in %s", rendered)
	}
	if strings.Contains(rendered, `<strong class="gomix-syntax__emphasis">Renderer`) {
		t.Errorf("part of a longer token was emphasized in %s", rendered)
	}
}

// A block of code reads left to right on a page written right to left too.
func TestCodeReadsLeftToRight(t *testing.T) {
	if html := Code("a := 1").Element().Render(); !strings.Contains(html, `dir="ltr"`) {
		t.Errorf("the code does not read left to right:\n%s", html)
	}
}
