package addon

import (
	"strconv"
	"strings"
	"unicode"
)

// cataloguePart is one subpage of the font catalogue: the families whose
// names start with a letter from first to last.
type cataloguePart struct {
	first rune
	last  rune
}

// catalogueParts split the catalogue into pages of a few hundred families.
var catalogueParts = []cataloguePart{
	{'A', 'C'}, {'D', 'K'}, {'L', 'N'}, {'O', 'R'}, {'S', 'Z'},
}

func init() {
	for _, part := range catalogueParts {
		RegisterSubpage(DocumentationPage{
			Section: Addons,
			Slug:    "google-fonts/" + part.slug(),
			Title:   "Google Fonts: " + part.label(),
			Summary: "Every Google Fonts family from " + part.label() + ", with its Go names.",
			Content: part.page,
		})
	}
}

// slug is the part's address below the Google Fonts page, such as "a-c".
func (part cataloguePart) slug() string {
	return strings.ToLower(string(part.first) + "-" + string(part.last))
}

// label names the part's letters, such as "A to C".
func (part cataloguePart) label() string {
	return string(part.first) + " to " + string(part.last)
}

// path is where the part is served.
func (part cataloguePart) path() string {
	return "/addons/google-fonts/" + part.slug()
}

// fonts are the catalogue's families in this part.
func (part cataloguePart) fonts() []CatalogueFont {
	var fonts []CatalogueFont
	for _, font := range fontCatalogue {
		initial := unicode.ToUpper([]rune(font.Family)[0])
		if initial >= part.first && initial <= part.last {
			fonts = append(fonts, font)
		}
	}
	return fonts
}

func (part cataloguePart) page() IsComponent {
	fonts := part.fonts()
	return Content(
		Headline("Google Fonts: "+part.label()),
		Lead(strconv.Itoa(len(fonts))+" families. Load one with its loader and Install, or with a link to its Link; apply it with its style."),
		catalogueNavigation(),
		catalogueCards(fonts),
		catalogueNavigation(),
	)
}

// catalogueNavigation links the catalogue's parts and the Google Fonts
// page.
func catalogueNavigation() *HtmlElement {
	navigation := catalogueRecipe.Part(Nav().Element(), catalogueNavigationPart)
	navigation.Children(catalogueRecipe.Part(A(Text("Google Fonts")).Href("/addons/google-fonts").Element(), catalogueLink))
	for _, part := range catalogueParts {
		navigation.Children(catalogueRecipe.Part(A(Text(part.label())).Href(part.path()).Element(), catalogueLink))
	}
	return navigation
}

// catalogueSampleText is the word each card writes in its family's
// typeface. Its loader downloads these letters alone.
const catalogueSampleText = "Handgloves"

// catalogueCards shows each font as a card: its family, a sample word in
// the family's own typeface, and the Go names of its style and its loader.
// The family's name stays in the site's typeface, so an icon or symbol
// font still reads. A card links its font's stylesheet only once it comes
// near the viewport, so a page loads the fonts a reader scrolls to, not
// every family it lists.
func catalogueCards(fonts []CatalogueFont) *HtmlElement {
	grid := catalogueRecipe.Part(Div().Element(), RootPart)
	for _, font := range fonts {
		sample := Span(Text(catalogueSampleText)).Element().Style(font.Apply)
		sample.Aria("hidden", "true")
		card := catalogueRecipe.Part(Div(
			catalogueRecipe.Part(Span(Text(font.Family)).Element(), catalogueFamily),
			catalogueRecipe.Part(sample, catalogueSample),
			catalogueRecipe.Part(Span(Text(font.Style)).Element(), catalogueName),
			catalogueRecipe.Part(Span(Text(font.Loader)).Element(), catalogueName),
		).Element(), catalogueCard)
		grid.Children(LazyStylesheet(card, font.Sample.Link()))
	}
	return grid
}
