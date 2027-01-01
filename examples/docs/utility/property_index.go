package utility

// propertyIndex is a gallery of the property pages for each group of
// utilities, a card for each property with its picture and what it does.
func propertyIndex() IsElement {
	groups := []IsElement{}
	for _, category := range utilityCategories {
		cards := []IsComponent{}
		for _, family := range category.Families {
			address := LocationPath("/styles/" + propertySlug(family.Property))
			cards = append(cards, SectionGalleryCard(Styles, propertyTitle(family.Property), propertyDescriptions[family.Property], address))
		}
		groups = append(groups, Section(
			H3(Translation(category.Group.Title)).Element().Style(indexGroupTitleStyle...),
			Gallery(cards...),
		).Element().Style(indexGroupStyle...))
	}
	return Div(groups...).Element()
}

var (
	indexGroupStyle      = []ApplyProp{Mb(10)}
	indexGroupTitleStyle = []ApplyProp{TextLg(), FontSemibold(), TextColor(TokenInk), Mb(4)}
)
