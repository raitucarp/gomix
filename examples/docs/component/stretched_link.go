package component

func init() {
	Register(ComponentPage{
		Name:        "StretchedLink",
		Summary:     "Makes a whole card clickable through one real link, while other links inside keep working.",
		AlsoKnownAs: []string{"LinkOverlay", "LinkBox", "Link area delegation (Open UI)", "Clickable card"},
		Examples: []Demonstration{
			Demonstrate("Article card", articleCard),
			Demonstrate("A list of cards", cardList),
		},
		Parts: []AnatomyPart{
			Anatomy("StretchedLinkBox", "div", "The clickable area, such as a card; Article renders an article."),
			Anatomy("StretchedLink", "a", "The link inside the box, usually around its title; it is stretched over the box."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the stretched link, then to other links in the box; the box shows the focus ring."),
			Keystroke("Enter", "Follows the focused link."),
		},
		Accessibility: []string{
			"Only the title is a link, so screen readers announce a short link name instead of the whole card's text.",
			"A pseudo-element stretches the link over the box; other links and controls inside the box sit above it and keep working.",
			"Middle click and the context menu work anywhere on the card, because what is clicked is the real link.",
		},
	})
}

func articleCard() IsComponent {
	return StretchedLinkBox(
		StyledText(Text("Release notes · 5 minute read")).SizeSmall().ToneMuted(),
		Heading(StretchedLink(Text("Recipes, palettes and dark mode")).Href("#release")).SizeLarge(),
		StyledText(Text("Every component now draws its colours from Radix scales, in light and dark.")),
		StyledText(Text("By "), Link(Text("the gomix team")).Href("#team").VariantUnderlined()).SizeSmall(),
	).Article().Component().
		Grid().Gap(2).MaxW(112).P(5).
		Border().BorderColor(TokenEdge).RoundedLg().
		StyleHover(BgColor(TokenSurfaceSoft))
}

func cardList() IsComponent {
	return SimpleGrid(
		StretchedLinkCard("Quick start", "Install gomix and serve your first page.", "#quick-start"),
		StretchedLinkCard("Styling", "Utilities that compile to scoped CSS.", "#styling"),
		StretchedLinkCard("Recipes", "The default look of every component.", "#recipes"),
	).Gap(3).Component().StyleMd(GridCols(3))
}

// StretchedLinkCard is a card that its title's stretched link makes
// clickable.
func StretchedLinkCard(title string, summary string, address string) IsComponent {
	return StretchedLinkBox(
		Heading(StretchedLink(Text(title)).Href(address)).SizeMedium(),
		StyledText(Text(summary)).SizeSmall().ToneMuted(),
	).Component().Grid().Gap(1).P(4).Border().BorderColor(TokenEdge).RoundedLg().StyleHover(BorderColor(TokenEdgeStrong))
}
