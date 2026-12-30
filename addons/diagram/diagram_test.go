package diagram

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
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

func TestFlowchartSource(t *testing.T) {
	got := Flowchart(
		Node("code", "Go code"),
		Node("page", `An "HTML" page`).Round(),
		Node("store", "SQLite").Database(),
		Node("ok?", "Valid?").Diamond(),
		Link("code", "page").Text("renders"),
		Link("page", "store").Dotted(),
		Link("store", "ok?").Thick(),
	).DirectionLeftToRight().Source()
	want := "flowchart LR\n" +
		"  code[\"Go code\"]\n" +
		"  page(\"An #quot;HTML#quot; page\")\n" +
		"  store[(\"SQLite\")]\n" +
		"  ok_{\"Valid?\"}\n" +
		"  code --> |\"renders\"| page\n" +
		"  page -.-> store\n" +
		"  store ==> ok_\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestIdentifiers(t *testing.T) {
	for id, want := range map[string]string{"a b": "a_b", "1st": "node_1st", "": "node_", "x-->y": "x___y"} {
		if got := identifier(id); got != want {
			t.Errorf("identifier(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestDiagramElement(t *testing.T) {
	markup := render(t, Diagram("sequenceDiagram\n  A->>B: hi").Label("A greets B").Element().GetNode())
	for _, want := range []string{`<pre data-diagram="mermaid"`, `aria-label="A greets B"`, "A-&gt;&gt;B: hi"} {
		if !strings.Contains(markup, want) {
			t.Errorf("diagram lacks %s:\n%s", want, markup)
		}
	}
}

func TestPageLoadsMermaidOnlyWhenUsed(t *testing.T) {
	loaded = Version
	plain := element.Div(element.P(element.Text("words"))).Element().GetNode()
	if diagramPage(theme.Default, plain) != "" || strings.Contains(render(t, plain), "mermaid") {
		t.Error("a page without diagrams loads Mermaid")
	}
	page := element.Div(Flowchart(Node("a", "A"))).Element().GetNode()
	markup := ""
	if diagramPage(theme.Default, page) != "" {
		markup = render(t, page)
	}
	if !strings.Contains(markup, "mermaid@"+Version+"/dist/mermaid.esm.min.mjs") || !strings.Contains(markup, "@viz-js/viz@"+GraphvizVersion+"/dist/viz.js") {
		t.Error("a page with a diagram does not load Mermaid")
	}
}

func TestAssetsParse(t *testing.T) {
	if _, err := js.Parse(parse.NewInputString(drawScript), js.Options{}); err != nil {
		t.Fatalf("draw.js: %v", err)
	}
	minifier := minify.New()
	minifier.AddFunc("text/css", css.Minify)
	if _, err := minifier.String("text/css", stylesheet); err != nil {
		t.Fatalf("diagram.css: %v", err)
	}
}

func TestGraphSource(t *testing.T) {
	got := Graph(
		Node("api", `The "API"`).Database(),
		Node("web", "Web"),
		Link("web", "api").Text("calls").Dotted(),
		Link("api", "web").Plain(),
	).DirectionLeftToRight().Source()
	for _, want := range []string{
		"digraph {\n",
		"rankdir=LR",
		`  "api" [label="The \"API\"" shape=cylinder]`,
		`  "web" [label="Web" shape=box]`,
		`  "web" -> "api" [label="calls" style=dashed]`,
		`  "api" -> "web" [ dir=none]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("graph lacks %s:\n%s", want, got)
		}
	}
	if undirected := Graph(Link("a", "b")).Undirected().Source(); !strings.HasPrefix(undirected, "graph {") || !strings.Contains(undirected, `"a" -- "b"`) {
		t.Errorf("undirected graph:\n%s", undirected)
	}
}

func TestGraphElement(t *testing.T) {
	markup := render(t, Graph(Node("a", "A")).EngineCircular().Label("One node").Element().GetNode())
	for _, want := range []string{`data-diagram="dot"`, `data-diagram-engine="circo"`, `data-diagram-themed`, `aria-label="One node"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("graph element lacks %s:\n%s", want, markup)
		}
	}
	if raw := render(t, Dot("digraph { a -> b }").Element().GetNode()); strings.Contains(raw, "themed") {
		t.Error("a DOT source is themed")
	}
}
