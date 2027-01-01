package site

// RelatedLink is a link from a page to another page of the site.
type RelatedLink struct {
	Title string
	Path  string
}

// The parts of a list of related links.
const relatedLinkItem = "link"

var relatedLinksRecipe = NewRecipe("site-related-links",
	RecipeBase(
		RootStyle(CssFlex(), FlexCol(), Gap(2), Mb(6), TextSm()),
		PartStyle(relatedLinkItem, TextColor(TokenPaletteInk), FontMedium()),
	),
)

// RelatedLinks lists links to other pages of the site, at the end of a
// page or a section.
func RelatedLinks(links ...RelatedLink) *HtmlElement {
	list := relatedLinksRecipe.Part(Ul().Element(), RootPart).InLanguage(LanguageEnglish)
	for _, link := range links {
		list.Children(Li(relatedLinksRecipe.Part(A(Text(link.Title)).Href(link.Path).Element(), relatedLinkItem)))
	}
	return list
}
