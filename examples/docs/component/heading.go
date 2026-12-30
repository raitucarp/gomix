package component

func init() {
	Register(ComponentPage{
		Name:        "Heading",
		Summary:     "A section heading, drawn at any size while keeping its place in the outline.",
		AlsoKnownAs: []string{"Title"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicHeading),
			Demonstrate("Sizes", headingSizes),
			Demonstrate("Levels", headingLevels),
			Demonstrate("Weights", headingWeights),
			Demonstrate("Truncation and line clamp", truncatedHeadings),
			Demonstrate("With a highlight", headingWithHighlight),
			Demonstrate("Composition", headingComposition),
		},
		Parts: []AnatomyPart{
			Anatomy("Heading", "h2", "The heading. As sets its level, h1 to h6."),
		},
		Accessibility: []string{
			"Pick the level for the document outline and the size for the design: a level 3 heading can be large and a level 1 heading small.",
			"Screen reader users move through a page by its headings, so keep levels in order without skipping.",
		},
	})
}

func basicHeading() IsComponent {
	return Heading(Text("Build web apps in Go"))
}

func headingSizes() IsComponent {
	return Div(
		Heading(Text("Extra small")).SizeExtraSmall(),
		Heading(Text("Small")).SizeSmall(),
		Heading(Text("Medium")).SizeMedium(),
		Heading(Text("Large")).SizeLarge(),
		Heading(Text("Extra large")).SizeExtraLarge(),
		Heading(Text("2xl")).Size2xl(),
		Heading(Text("3xl")).Size3xl(),
		Heading(Text("4xl")).Size4xl(),
		Heading(Text("5xl")).Size5xl(),
		Heading(Text("6xl")).Size6xl(),
		Heading(Text("7xl")).Size7xl(),
	).Element().Style(CssGrid(), Gap(3))
}

func headingLevels() IsComponent {
	return Div(
		Heading(Text("Level 1: the page title")).AsLevel1().Size3xl(),
		Heading(Text("Level 2: a section")).AsLevel2().Size2xl(),
		Heading(Text("Level 3: a subsection")).AsLevel3().SizeExtraLarge(),
		Heading(Text("Level 4: a group of details")).AsLevel4().SizeLarge(),
	).Element().Style(CssGrid(), Gap(3))
}

func headingWeights() IsComponent {
	return Div(
		Heading(Text("Normal")).WeightNormal(),
		Heading(Text("Medium")).WeightMedium(),
		Heading(Text("Semibold")).WeightSemibold(),
		Heading(Text("Bold")).WeightBold(),
		Heading(Text("Extra bold")).WeightExtrabold(),
	).Element().Style(CssGrid(), Gap(2))
}

func truncatedHeadings() IsComponent {
	return Div(
		Heading(Text("Faster recipes, dark mode for every component and a new documentation site")).SizeLarge().Truncate(),
		Heading(Text("Faster recipes, dark mode for every component, a new documentation site and much more in this release")).SizeLarge().LineClamp(2),
	).Element().Style(CssGrid(), Gap(4), MaxW(96))
}

func headingWithHighlight() IsComponent {
	return Heading(
		Highlight("Server-rendered pages, written in Go", "Server-rendered", "Go").VariantTextOnly().PaletteBlue(),
	).Size3xl()
}

func headingComposition() IsComponent {
	return Div(
		Heading(Text("Typography")).AsLevel3().SizeLarge(),
		StyledText(Text("Text, headings, links, code and the rest of the components for words on a page.")).ToneMuted(),
	).Element().Style(CssGrid(), Gap(1))
}
