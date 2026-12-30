package guide

// relatedLink is a link from a guide to another page of the site.
type relatedLink struct {
	Title string
	Path  string
}

// The parts of a list of related links.
const relatedLinkItem = "link"

var relatedLinksRecipe = NewRecipe("guide-related-links",
	RecipeBase(
		RootStyle(CssFlex(), FlexCol(), Gap(2), Mb(6), TextSm()),
		PartStyle(relatedLinkItem, TextColor(TokenPaletteInk), FontMedium()),
	),
)

// relatedLinks lists links to other pages of the site.
func relatedLinks(links ...relatedLink) *HtmlElement {
	list := relatedLinksRecipe.Part(Ul().Element(), RootPart)
	for _, link := range links {
		list.Children(Li(relatedLinksRecipe.Part(A(Text(link.Title)).Href(link.Path).Element(), relatedLinkItem)))
	}
	return list
}
