package component

func init() {
	Register(ComponentPage{
		Name:        "Text",
		Summary:     "A run of text with a size, a weight and a tone.",
		AlsoKnownAs: []string{"StyledText (its gomix name, since Text is the text node)", "Text (Open UI)", "Typography"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicText),
			Demonstrate("Sizes", textSizes),
			Demonstrate("Weights", textWeights),
			Demonstrate("Tones", textTones),
			Demonstrate("As another element", textAsAnotherElement),
			Demonstrate("Truncation", truncatedText),
			Demonstrate("Line clamp", clampedText),
			Demonstrate("With inline components", textWithInlineComponents),
		},
		Parts: []AnatomyPart{
			Anatomy("StyledText", "p", "The text. As renders a span, label, strong or small element instead."),
		},
		Accessibility: []string{
			"A text is a paragraph unless As picks another element: choose the element for its meaning, and the size for its look.",
			"Tones colour the text by meaning; pair an error or warning tone with words that say so, since colour alone is not enough.",
			"Truncated and clamped text is still all in the page, so screen readers read it whole.",
		},
	})
}

func basicText() IsComponent {
	return StyledText(Text("gomix renders every page on the server, so the first paint is complete HTML and CSS."))
}

func textSizes() IsComponent {
	return Div(
		StyledText(Text("Extra small, for fine print")).SizeExtraSmall(),
		StyledText(Text("Small, for secondary text")).SizeSmall(),
		StyledText(Text("Medium, for body text")).SizeMedium(),
		StyledText(Text("Large, for lead paragraphs")).SizeLarge(),
		StyledText(Text("Extra large, for callouts")).SizeExtraLarge(),
		StyledText(Text("2xl, for statements")).Size2xl(),
	).Element().Style(CssGrid(), Gap(3))
}

func textWeights() IsComponent {
	return Div(
		StyledText(Text("Light")).WeightLight(),
		StyledText(Text("Normal")).WeightNormal(),
		StyledText(Text("Medium")).WeightMedium(),
		StyledText(Text("Semibold")).WeightSemibold(),
		StyledText(Text("Bold")).WeightBold(),
	).Element().Style(CssGrid(), Gap(2))
}

func textTones() IsComponent {
	return Div(
		StyledText(Text("Muted: a description under a title.")).ToneMuted(),
		StyledText(Text("Subtle: a hint that can be skipped.")).ToneSubtle(),
		StyledText(Text("Error: the card was declined.")).ToneError(),
		StyledText(Text("Warning: your trial ends in three days.")).ToneWarning(),
		StyledText(Text("Success: your changes are saved.")).ToneSuccess(),
		StyledText(Text("Info: a new version is available.")).ToneInfo(),
	).Element().Style(CssGrid(), Gap(2))
}

func textAsAnotherElement() IsComponent {
	return StyledText(
		Text("Plans start at "),
		StyledText(Text("$9 a month")).AsStrong().WeightBold(),
		Text(". "),
		StyledText(Text("Taxes may apply.")).AsSmall().ToneMuted(),
	)
}

func truncatedText() IsComponent {
	return Div(
		StyledText(Text("Release notes: faster recipes, dark mode for every component, and a new documentation site.")).Truncate(),
	).Element().Style(MaxW(72))
}

func clampedText() IsComponent {
	return Div(
		StyledText(Text("Components are styled by recipes: base styles for each part, variants chosen by data attributes, and defaults. " +
			"A page includes the CSS of the recipes it uses once, however many times a component appears, " +
			"in a cascade layer below utility styles, so a style set on one element always wins.")).LineClamp(2),
	).Element().Style(MaxW(96))
}

func textWithInlineComponents() IsComponent {
	return StyledText(
		Text("Press "),
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("K"))).SizeSmall(),
		Text(" to search, run "),
		Code(Text("go generate")),
		Text(" after editing, and remember that recipes are compiled "),
		Em(Text("once")),
		Text(" per page."),
	).Element().Style(Leading(8))
}
