package component

func init() {
	Register(ComponentPage{
		Name:        "Box",
		Summary:     "The plainest layout component: an element that holds children and takes utility styles.",
		AlsoKnownAs: []string{"View", "Div"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicBox),
			Demonstrate("As another element", boxAsElement),
			Demonstrate("Composition", boxComposition),
		},
		Parts: []AnatomyPart{
			Anatomy("Box", "div", "Holds its children; styled by the utilities it is given."),
		},
		Accessibility: []string{
			"A box is a div with no role. Render it as a section, an article, an aside or a nav when the content has that meaning, so the page keeps its landmarks.",
		},
	})
}

func basicBox() IsComponent {
	return Box(
		Text("Free delivery on orders over 50 euros."),
	).Style(Px(4), Py(3), Border(), BorderColor(TokenEdge), RoundedLg(), BgColor(TokenSurfaceSoft))
}

func boxAsElement() IsComponent {
	return Box(
		Flex(
			Link(Text("Home")).Href("#"),
			Link(Text("Pricing")).Href("#"),
			Link(Text("Contact")).Href("#"),
		).Gap(4),
	).AsNavigation()
}

func boxComposition() IsComponent {
	return Box(
		Stack(
			Box(Text("Two bedrooms, one bathroom")).Style(TextXs(), Uppercase(), TextColor(TokenInkSoft)),
			Box(Text("Bright flat near the harbour")).Style(FontSemibold(), TextLg()),
			Box(Text("1 450 euros a month")).Style(TextColor(TokenInkSoft)),
		).Gap(1),
	).AsArticle().Style(Px(5), Py(4), MaxW(80), Border(), BorderColor(TokenEdge), RoundedLg())
}

// LayoutTile is a labelled block the layout examples arrange.
func LayoutTile(label string) *BoxRootComponent {
	return Box(Text(label)).Style(
		Px(4), Py(3), RoundedMd(), TextSm(), FontMedium(),
		BgColor(TokenSurfaceTint), Border(), BorderColor(TokenEdge),
	)
}
