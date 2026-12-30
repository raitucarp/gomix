package component

func init() {
	Register(ComponentPage{
		Name:        "Highlight",
		Summary:     "Marks the parts of a text that match a query, such as a search term in its results.",
		AlsoKnownAs: []string{"Search highlight", "Text match"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicHighlight),
			Demonstrate("Several queries", highlightSeveralQueries),
			Demonstrate("Matching options", highlightMatchingOptions),
			Demonstrate("Variants", highlightVariants),
			Demonstrate("Search results", highlightSearchResults),
		},
		Parts: []AnatomyPart{
			Anatomy("Highlight", "span", "The text, split around its matches."),
			Anatomy("match", "mark", "Each match of a query."),
		},
		Accessibility: []string{
			"The matching happens on the server, so the page needs no script and the text reads the same with or without the marks.",
			"Matches are native mark elements; most screen readers do not announce them, so the results should make sense without them.",
		},
	})
}

func basicHighlight() IsComponent {
	return Highlight("Components are styled by recipes, compiled once per page.", "recipes")
}

func highlightSeveralQueries() IsComponent {
	return Highlight("Write pages, styles and behaviour in Go, then serve them or generate a static site.", "pages", "styles", "static site")
}

func highlightMatchingOptions() IsComponent {
	return Div(
		Highlight("Art starts the party; art is everywhere.", "art"),
		Highlight("Art starts the party; art is everywhere.", "art").IgnoreCase(),
		Highlight("Art starts the party; art is everywhere.", "art").IgnoreCase().WholeWords(),
		Highlight("Art starts the party; art is everywhere.", "art").IgnoreCase().FirstOnly(),
	).Element().Style(CssGrid(), Gap(2))
}

func highlightVariants() IsComponent {
	return Div(
		Highlight("Subtle tints the match.", "match").VariantSubtle(),
		Highlight("Solid fills the match.", "match").VariantSolid(),
		Highlight("Text only colours the match.", "match").VariantTextOnly(),
		Highlight("Green and pink palettes for the match.", "match").PaletteGreen(),
		Highlight("Green and pink palettes for the match.", "match").PalettePink().VariantSolid(),
	).Element().Style(CssGrid(), Gap(2))
}

func highlightSearchResults() IsComponent {
	query := "dark mode"
	return Div(
		StyledText(Text("Results for "), Code(Text(query))).ToneMuted().SizeSmall(),
		Heading(Highlight("Colour palettes and dark mode", query).IgnoreCase()).SizeMedium(),
		StyledText(Highlight("Every token has a light and a dark value; the page follows the reader's dark mode preference.", query).IgnoreCase()).SizeSmall(),
		Heading(Highlight("Dark mode for every component", query).IgnoreCase()).SizeMedium(),
		StyledText(Highlight("Recipes refer to semantic tokens, so Dark Mode works without extra CSS.", query).IgnoreCase()).SizeSmall(),
	).Element().Style(CssGrid(), Gap(2))
}
