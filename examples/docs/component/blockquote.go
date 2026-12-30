package component

func init() {
	Register(ComponentPage{
		Name:        "Blockquote",
		Summary:     "A quotation from another source, with its attribution.",
		AlsoKnownAs: []string{"Quote", "Pull quote"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicBlockquote),
			Demonstrate("With a cite", blockquoteWithCite),
			Demonstrate("Variants", blockquoteVariants),
			Demonstrate("Palettes", blockquotePalettes),
			Demonstrate("Alignment", blockquoteAlignment),
			Demonstrate("With an icon", blockquoteWithIcon),
		},
		Parts: []AnatomyPart{
			Anatomy("Blockquote", "figure", "Holds the quotation and its attribution."),
			Anatomy("BlockquoteIcon", "svg", "An optional quotation mark, hidden from assistive technology."),
			Anatomy("BlockquoteContent", "blockquote", "The quoted words; Cite records the source's address."),
			Anatomy("BlockquoteCaption", "figcaption", "Who said it, or where it comes from."),
		},
		Accessibility: []string{
			"The figure, blockquote and figcaption pattern ties the quoted words to their attribution for assistive technology.",
			"Wrap the name of the work or the person in Cite inside the caption.",
		},
	})
}

func basicBlockquote() IsComponent {
	return Blockquote(
		BlockquoteContent(Text("Simplicity is prerequisite for reliability.")),
	)
}

func blockquoteWithCite() IsComponent {
	return Blockquote(
		BlockquoteContent(Text("Clear is better than clever.")).Cite("https://go-proverbs.github.io"),
		BlockquoteCaption(Text("— "), Cite(Text("Go Proverbs"))),
	)
}

func blockquoteVariants() IsComponent {
	return Div(
		Blockquote(BlockquoteContent(Text("Subtle draws a light bar."))).VariantSubtle(),
		Blockquote(BlockquoteContent(Text("Solid draws a strong bar."))).VariantSolid(),
		Blockquote(BlockquoteContent(Text("Plain draws no bar."))).VariantPlain(),
	).Element().Style(CssGrid(), Gap(6))
}

func blockquotePalettes() IsComponent {
	return Div(
		Blockquote(BlockquoteContent(Text("A little copying is better than a little dependency."))).VariantSolid().PaletteTeal(),
		Blockquote(BlockquoteContent(Text("Don't communicate by sharing memory, share memory by communicating."))).VariantSolid().PalettePurple(),
		Blockquote(BlockquoteContent(Text("Errors are values."))).VariantSolid().PaletteOrange(),
	).Element().Style(CssGrid(), Gap(6))
}

func blockquoteAlignment() IsComponent {
	return Div(
		Blockquote(BlockquoteContent(Text("Start")), BlockquoteCaption(Text("Aligned to the start"))).AlignStart(),
		Blockquote(BlockquoteContent(Text("Center")), BlockquoteCaption(Text("Centred"))).AlignCenter().VariantPlain(),
		Blockquote(BlockquoteContent(Text("End")), BlockquoteCaption(Text("Aligned to the end"))).AlignEnd(),
	).Element().Style(CssGrid(), Gap(6))
}

func blockquoteWithIcon() IsComponent {
	return Blockquote(
		BlockquoteIcon(),
		BlockquoteContent(Text("The bigger the interface, the weaker the abstraction.")).Element().Style(TextXl()),
		BlockquoteCaption(Cite(Text("Rob Pike"))),
	).VariantPlain().PaletteBlue()
}
