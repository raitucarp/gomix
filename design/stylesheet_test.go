package design

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
	"golang.org/x/net/html"
)

// harbour is the design system the tests style pages with.
func harbour(name string) *Definition {
	ui.NewRecipe("test-card", ui.RecipeBase(ui.RootStyle(styles.CSSProperty("padding", "1rem"))))
	return System(name,
		ColorScale("brand", "#0e7490"),
		ColorScale("sun", "#ffe629"),
		TextStyle("heading", value.Rem[float64](2.5), Weight(700), LineHeight(1.1)),
		Role(ui.TokenSurface, FromScale("brand", 25)),
		DefaultPalette("sun"),
		Mode("compact",
			Settings(theme.Variable(theme.Radius, "md", "0")),
			Role(ui.TokenInk, Color("#000000")),
		),
		Component("test-card", ui.RecipeVariant(ui.KeyVariant, "harbour", ui.RootStyle(styles.CSSProperty("border-width", "2px")))),
	)
}

// page parses markup into a page tree.
func page(t *testing.T, markup string) *html.Node {
	t.Helper()
	root, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// mustContain fails for each piece css lacks.
func mustContain(t *testing.T, css string, pieces ...string) {
	t.Helper()
	for _, piece := range pieces {
		if !strings.Contains(css, piece) {
			t.Errorf("missing %s", piece)
		}
	}
	if t.Failed() {
		t.Log(css)
	}
}

// Inside an element it is applied to, a design system sets its scales,
// roles, palette, modes and component looks, in light and dark mode.
func TestStylesheetInsideAnElement(t *testing.T) {
	definition := harbour("Harbour Scoped")
	markup := definition.Apply(element.Div(element.Span())).Render()
	if !strings.Contains(markup, `data-design="harbour-scoped"`) {
		t.Fatalf("markup: %s", markup)
	}
	css := components.PageStyles(theme.Default, page(t, markup+`<p data-scope="test-card"></p>`))
	scope := `[data-design="harbour-scoped"]`
	mustContain(t, css,
		scope+"{",
		"--color-brand-700:#0e7490",
		"--color-brand-dark-700:#0e7490",
		"--text-heading--font-weight:700",
		"--gomix-surface:var(--color-brand-25)",
		"--gomix-palette-fill:var(--color-sun-700)",
		":root:not([data-color-scheme=light]) "+scope+"{",
		"--gomix-surface:var(--color-brand-dark-25)",
		scope+`[data-design-mode~="compact"],`+scope+` [data-design-mode~="compact"]{`,
		"--radius-md:0",
		"--gomix-ink:#000000",
		scope+`[data-palette="sun"],`+scope+` [data-palette="sun"]{--gomix-palette-on-fill:var(--color-gray-950)}`,
		scope+` .gomix-test-card[data-variant="harbour"]{border-width:2px}`,
	)
	if strings.Contains(css, `[data-palette="brand"]{--gomix-palette-on-fill`) {
		t.Error("brand is dark enough for white text")
	}
}

// A design system whose theme styles the page sets its roles on the root
// and leaves the theme's own variables to the theme.
func TestStylesheetOnTheRoot(t *testing.T) {
	definition := harbour("Harbour Root")
	css := components.PageStyles(definition.Theme(), page(t, "<p></p>"))
	mustContain(t, css,
		":root{",
		"--gomix-surface:var(--color-brand-25)",
		":root:not([data-color-scheme=light]){",
		`:root[data-design-mode~="compact"],:root [data-design-mode~="compact"]{`,
		`:root:not([data-color-scheme=light])[data-design-mode~="compact"]`,
	)
	if strings.Contains(css, "--color-brand-700:") {
		t.Error("the page's theme already sets the scale")
	}
	if strings.Contains(css, ".gomix-test-card") {
		t.Error("component looks on the root belong to the registered recipes")
	}
}

// A page that neither uses a design system's theme nor applies one gets
// none of its CSS.
func TestStylesheetOnlyWhereUsed(t *testing.T) {
	harbour("Harbour Unused").Theme()
	if css := components.PageStyles(theme.Default, page(t, "<p></p>")); strings.Contains(css, "harbour") {
		t.Errorf("unused design system styled the page: %s", css)
	}
}

// A slug is the name in lower case with hyphens between words.
func TestSlug(t *testing.T) {
	if slug := System("  Harbour Design, 2 ").Slug(); slug != "harbour-design-2" {
		t.Errorf("slug: %q", slug)
	}
}

// A text style sets its variables, and Typography reads them.
func TestTextStyle(t *testing.T) {
	variables := harbour("Harbour Text").Theme().Variables()[theme.Text]
	if variables["heading"] != "2.5rem" || variables["heading--line-height"] != "1.1" {
		t.Errorf("text variables: %v", variables)
	}
	rules := strings.Join(styles.Rules(theme.Default, ".title", Typography("heading")), "")
	mustContain(t, rules, "font-size:var(--text-heading)", "font-weight:var(--text-heading--font-weight)", "line-height:var(--text-heading--line-height)")
}

// Fonts with spaces in their names are quoted.
func TestFontFamily(t *testing.T) {
	if family := FontFamily("Iowan Old Style", "serif").value; family != `"Iowan Old Style", serif` {
		t.Errorf("family: %s", family)
	}
}

// Steps set by hand replace the ones worked out.
func TestScaleStepsByHand(t *testing.T) {
	colors := System("Hand", ColorScale("brand", "#0e7490", LightStep(25, "#ffffff"), DarkStep(950, "#eeeeee"))).Theme().Variables()[theme.Color]
	if colors["brand-25"] != "#ffffff" || colors["brand-dark-950"] != "#eeeeee" {
		t.Errorf("steps: %s %s", colors["brand-25"], colors["brand-dark-950"])
	}
}

// Using a design system across an app registers its component looks,
// defaults included.
func TestExtendComponents(t *testing.T) {
	definition := System("Extending", Component("test-extend", ui.RecipeDefault(ui.KeySize, "lg")))
	ui.NewRecipe("test-extend")
	definition.extendComponents()
	registered, _ := ui.RecipeByName("test-extend")
	if registered.Default(ui.KeySize) != "lg" {
		t.Error("the registered recipe lacks the design system's default")
	}
}

// A scale step is a value utilities take.
func TestScaleColor(t *testing.T) {
	if got := ScaleColor("brand-dark", 700).Value(); got != "var(--color-brand-dark-700)" {
		t.Errorf("scale colour: %s", got)
	}
}
