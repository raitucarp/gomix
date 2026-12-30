package chart

import (
	"encoding/json"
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

// described reads back the description a chart writes into its figure.
func described(t *testing.T, chart *ChartComponent) description {
	t.Helper()
	markup := render(t, chart.Element().GetNode())
	marker := `data-chart-description="">`
	start := strings.Index(markup, marker) + len(marker)
	end := strings.Index(markup[start:], "</script>")
	var read description
	if err := json.Unmarshal([]byte(markup[start:start+end]), &read); err != nil {
		t.Fatalf("description is not JSON: %v\n%s", err, markup)
	}
	return read
}

func TestDescription(t *testing.T) {
	chart := Bar(
		Labels("Mon", "Tue"),
		Series("Orders", 12, 19).HuePink(),
		Series("Returns", 2, 3).Dashed(),
	).Title("Orders").Stacked().Horizontal().LegendBottom().Prefix("$").Range(0, 40)
	got := described(t, chart)
	if got.Kind != kindBar || len(got.Labels) != 2 || len(got.Series) != 2 || got.Series[0].Hue != HuePink ||
		!got.Series[1].Dashed || !got.Stacked || !got.Horizontal || got.Legend != LegendBottom ||
		got.Prefix != "$" || *got.Minimum != 0 || *got.Maximum != 40 {
		t.Errorf("description lost settings: %+v", got)
	}
}

func TestScatterPoints(t *testing.T) {
	got := described(t, Scatter(Points("Trees", At(1, 2), At(3, 4.5))))
	if got.Kind != kindScatter || len(got.Series[0].Points) != 2 || got.Series[0].Points[1].Y != 4.5 {
		t.Errorf("points lost: %+v", got)
	}
}

func TestFigure(t *testing.T) {
	markup := render(t, Line(Labels("A", "B"), Series("S", 1, 2)).Title("Trend").Height(200).Element().GetNode())
	for _, want := range []string{`data-chart`, `--gomix-chart-height:200px`, `role="img"`, `aria-label="Trend"`, `<th scope="row">B</th><td>2</td>`, `class="gomix-chart__data"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("figure lacks %s:\n%s", want, markup)
		}
	}
}

func TestDescriptionCannotCloseItsScript(t *testing.T) {
	markup := render(t, Line(Labels("</script><b>"), Series("x", 1)).Element().GetNode())
	if strings.Contains(markup, "</script><b>") {
		t.Error("a label closes the description's script")
	}
}

func TestPageLoadsChartJsOnlyWhenUsed(t *testing.T) {
	loaded = Version
	plain := element.Div(element.P(element.Text("text"))).Element().GetNode()
	if chartPage(theme.Default, plain) != "" || strings.Contains(render(t, plain), "chart.js") {
		t.Error("a page without charts loads Chart.js")
	}
	page := element.Div(Pie(Labels("A"), Series("S", 1))).Element().GetNode()
	stylesheetCSS := chartPage(theme.Default, page)
	if !strings.Contains(render(t, page), "chart.js@"+Version+"/dist/chart.umd.min.js") || stylesheetCSS == "" {
		t.Error("a page with a chart does not load Chart.js")
	}
}

func TestAssetsParse(t *testing.T) {
	if _, err := js.Parse(parse.NewInputString(drawScript), js.Options{}); err != nil {
		t.Fatalf("draw.js: %v", err)
	}
	minifier := minify.New()
	minifier.AddFunc("text/css", css.Minify)
	if _, err := minifier.String("text/css", stylesheet); err != nil {
		t.Fatalf("chart.css: %v", err)
	}
}
