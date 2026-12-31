package ui

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

var accordion = NewRecipe("test-accordion",
	RecipeBase(PartStyle("item", color("item"))),
	RecipeVariant(KeyVariant, "enclosed", PartStyle("item", color("enclosed"))),
	RecipeDefault(KeyVariant, "outline"),
)

// instance builds an accordion root with one item.
func instance(variant string, children ...element.IsElement) (*element.HtmlElement, *element.HtmlElement) {
	root := accordion.Part(element.Div().Element(), RootPart)
	if variant != "" {
		accordion.Set(root, KeyVariant, variant)
	}
	item := accordion.Part(element.Div().Element(), "item")
	item.Children(children...)
	root.Children(item)
	return root, item
}

func TestPartMarksClassAndDefaults(t *testing.T) {
	root, item := instance("")
	if got := root.GetAttribute("class"); got != "gomix-test-accordion" {
		t.Errorf("root class = %q", got)
	}
	if got := item.GetAttribute("class"); got != "gomix-test-accordion__item" {
		t.Errorf("item class = %q", got)
	}
	if root.GetData("variant") != "outline" || root.GetData("scope") != "test-accordion" || root.GetData("part") != "root" {
		t.Errorf("root attributes: %s", root.Render())
	}
}

func TestPageStylesPropagatesVariants(t *testing.T) {
	innerRoot, innerItem := instance("")
	outerRoot, outerItem := instance("enclosed", innerRoot)

	pageStyles(theme.Default, outerRoot.GetNode())

	if got := outerItem.GetData("variant"); got != "enclosed" {
		t.Errorf("outer item variant = %q, want enclosed", got)
	}
	if got := innerItem.GetData("variant"); got != "outline" {
		t.Errorf("nested item variant = %q, want its own root's outline", got)
	}
}

func TestPageStylesEmitsOnlyWhatIsUsed(t *testing.T) {
	plain := element.Div().Element()
	if got := pageStyles(theme.Default, plain.GetNode()); got != "" {
		t.Errorf("page without recipes or palettes: got %q, want nothing", got)
	}

	root, _ := instance("")
	page := element.Div().Element()
	page.Children(root)
	SetPalette(page, PaletteYellow)
	out := pageStyles(theme.Default, page.GetNode())

	assertValidCSS(t, components.LayerOrder+out)
	assertOrder(t, out,
		"@layer gomix.tokens{:root{color-scheme:light dark}",
		"--gomix-surface:var(--color-white)",
		"--gomix-palette-fill:var(--color-gray-700)",
		`[data-palette="yellow"]{`,
		"--gomix-palette-fill:var(--color-yellow-700)",
		"--gomix-palette-on-fill:var(--color-gray-950)",
		"@media (prefers-color-scheme: dark){:root:not([data-color-scheme=light]){",
		"--gomix-surface:var(--color-gray-dark-25)",
		`:root:not([data-color-scheme=light]) [data-palette="yellow"]{`,
		"--gomix-palette-fill:var(--color-yellow-dark-700)",
		":root[data-color-scheme=dark]{",
		"--gomix-surface:var(--color-gray-dark-25)",
		`:root[data-color-scheme=dark] [data-palette="yellow"]{`,
		"--gomix-palette-fill:var(--color-yellow-dark-700)",
		"@layer gomix.recipes{",
		".gomix-test-accordion__item{color:item}",
	)
	if strings.Contains(out, "test-order") || strings.Contains(out, `"blue"`) {
		t.Errorf("unused recipes or palettes emitted:\n%s", out)
	}
}

func TestPageStylesEmitsTokensUsedByElementStyles(t *testing.T) {
	plain := element.Div().Element().Style(styles.Flex())
	if css := pageStyles(theme.Default, plain.GetNode()); css != "" {
		t.Fatalf("page without tokens got styles: %s", css)
	}
	themed := element.Div().Element().Style(styles.BgColor(TokenSurface))
	css := pageStyles(theme.Default, themed.GetNode())
	if !strings.Contains(css, TokenSurface.Property()+":") {
		t.Errorf("token used by an element style was not defined: %s", css)
	}
}

// sizedAccordion has several variant keys, so propagation order shows.
var sizedAccordion = NewRecipe("test-sized-accordion",
	RecipeVariant(KeyVariant, "enclosed"),
	RecipeVariant(KeySize, "lg"),
	RecipeVariant(KeyOrientation, "vertical"),
)

func TestPropagatedVariantsFollowTheRecipeKeyOrder(t *testing.T) {
	want := `<div class="gomix-test-sized-accordion__item" data-scope="test-sized-accordion" data-part="item" data-variant="enclosed" data-size="lg" data-orientation="vertical"></div>`
	for range 50 {
		root := sizedAccordion.Part(element.Div().Element(), RootPart)
		sizedAccordion.Set(root, KeyOrientation, "vertical")
		sizedAccordion.Set(root, KeySize, "lg")
		sizedAccordion.Set(root, KeyVariant, "enclosed")
		item := sizedAccordion.Part(element.Div().Element(), "item")
		root.Children(item)

		propagateVariants(root.GetNode())

		if got := item.Render(); got != want {
			t.Fatalf("item = %s\nwant   %s", got, want)
		}
	}
}

// pageStyles joins the stylesheets of a page, as one stylesheet.
func pageStyles(t *theme.Theme, root *html.Node) string {
	return strings.Join(pageStylesheets(t, root), "\n")
}

// badge is a second recipe with rules of its own.
var badge = NewRecipe("test-badge", RecipeBase(PartStyle(RootPart, color("badge"))))

// Each recipe a page uses has a stylesheet of its own, after the tokens,
// and a recipe without rules has none.
func TestEachRecipeHasItsOwnStylesheet(t *testing.T) {
	outer, _ := instance("")
	inner := badge.Part(element.Div().Element(), RootPart)
	page := element.Div().Element()
	page.Children(outer, inner)
	stylesheets := pageStylesheets(theme.Default, page.GetNode())
	if len(stylesheets) != 3 || !strings.HasPrefix(stylesheets[0], "@layer gomix.tokens{") ||
		!strings.Contains(stylesheets[1], ".gomix-test-accordion__item{") || strings.Contains(stylesheets[1], "test-badge") ||
		!strings.Contains(stylesheets[2], ".gomix-test-badge{") {
		t.Errorf("stylesheets %q, want the tokens, then the accordion's, then the badge's", stylesheets)
	}
}
