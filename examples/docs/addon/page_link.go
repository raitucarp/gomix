package addon

// pageLink is a link to another page of the site.
type pageLink struct {
	Title string
	Path  string
}

// The parts of a list of links.
const linkItem = "link"

var linksRecipe = NewRecipe("addon-links",
	RecipeBase(
		RootStyle(CssFlex(), FlexCol(), Gap(2), Mb(6), TextSm()),
		PartStyle(linkItem, TextColor(TokenPaletteInk), FontMedium()),
	),
)

// pageLinks lists links to other pages of the site.
func pageLinks(links ...pageLink) *HtmlElement {
	list := linksRecipe.Part(Ul().Element(), RootPart)
	for _, link := range links {
		list.Children(Li(linksRecipe.Part(A(Text(link.Title)).Href(link.Path).Element(), linkItem)))
	}
	return list
}
