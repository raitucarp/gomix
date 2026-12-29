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
		catalogueTable(fonts),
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

// catalogueTable lists fonts with their style and loader names.
func catalogueTable(fonts []CatalogueFont) *HtmlElement {
	head := Tr().Element()
	for _, column := range []string{"Family", "Style", "Loader"} {
		head.Children(catalogueRecipe.Part(Th(Text(column)).Element(), catalogueHeading))
	}
	body := TBody().Element()
	for _, font := range fonts {
		body.Children(Tr(
			catalogueRecipe.Part(Td(Text(font.Family)).Element(), catalogueCell),
			catalogueRecipe.Part(Td(Text(font.Style)).Element(), catalogueName),
			catalogueRecipe.Part(Td(Text(font.Loader)).Element(), catalogueName),
		))
	}
	return catalogueRecipe.Part(Table(THead(head), body).Element(), RootPart)
}

// unquotableFamilies are the families with a word that starts with a
// digit: CSS reads such a name only in quotes.
func unquotableFamilies() []string {
	var families []string
	for _, font := range fontCatalogue {
		for _, word := range strings.Fields(font.Family) {
			if unicode.IsDigit([]rune(word)[0]) {
				families = append(families, font.Family)
				break
			}
		}
	}
	return families
}
