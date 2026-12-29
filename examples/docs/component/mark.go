package component

func init() {
	Register(ComponentPage{
		Name:        "Mark",
		Summary:     "Text marked for its relevance, like a highlighter pen.",
		AlsoKnownAs: []string{"Highlighted text"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicMark),
			Demonstrate("Variants", markVariants),
			Demonstrate("Palettes", markPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("Mark", "mark", "The marked text."),
		},
		Accessibility: []string{
			"Mark is the native mark element. Most screen readers do not announce it, so do not rely on it alone to carry meaning.",
			"To mark the matches of a search query, use Highlight.",
		},
	})
}

func basicMark() IsComponent {
	return StyledText(Text("Pages are "), Mark(Text("rendered on the server")), Text(", then enhanced in the browser."))
}

func markVariants() IsComponent {
	return Div(
		StyledText(Text("Subtle: "), Mark(Text("tints the background")).VariantSubtle()),
		StyledText(Text("Solid: "), Mark(Text("fills the background")).VariantSolid()),
		StyledText(Text("Text only: "), Mark(Text("colours the letters")).VariantTextOnly()),
		StyledText(Text("Plain: "), Mark(Text("keeps the text as it is")).VariantPlain()),
	).Element().Style(CssGrid(), Gap(2))
}

func markPalettes() IsComponent {
	return StyledText(
		Mark(Text("yellow")),
		Text(" "),
		Mark(Text("green")).PaletteGreen(),
		Text(" "),
		Mark(Text("blue")).PaletteBlue(),
		Text(" "),
		Mark(Text("pink")).PalettePink(),
		Text(" "),
		Mark(Text("purple")).PalettePurple().VariantSolid(),
	)
}
