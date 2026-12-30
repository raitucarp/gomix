package utility

// propertyIndex links to every property's page, under its group.
func propertyIndex() *HtmlElement {
	groups := []IsElement{}
	for _, category := range utilityCategories {
		links := []IsElement{}
		for _, family := range category.Families {
			links = append(links, Li(A(Text(propertyTitle(family.Property))).Href("/styles/"+propertySlug(family.Property))).Element().Style(indexLinkStyle...))
		}
		groups = append(groups, Div(
			H3(Text(category.Title)).Element().Style(indexGroupTitleStyle...),
			Ul(links...).Element().Style(indexListStyle...),
		).Element())
	}
	return Div(groups...).Element().Style(indexStyle...)
}

var (
	indexStyle           = []ApplyProp{CssGrid(), GridCols(1), Md(GridCols(2)), Lg(GridCols(3)), Gap(6), Mb(8)}
	indexGroupTitleStyle = []ApplyProp{TextSm(), FontSemibold(), TextColor(TokenInk), Mb(2)}
	indexListStyle       = []ApplyProp{CssFlex(), FlexCol(), Gap(1)}
	indexLinkStyle       = []ApplyProp{TextSm(), FontMono(), TextColor(TokenPaletteInk), Hover(Underline())}
)
