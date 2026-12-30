package component

func init() {
	Register(ComponentPage{
		Name:        "Separator",
		Summary:     "A line between pieces of content: horizontal or vertical, solid, dashed or dotted, optionally labelled.",
		AlsoKnownAs: []string{"Divider", "Horizontal rule", "Rule"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSeparator),
			Demonstrate("Between content", separatorBetweenContent),
			Demonstrate("Variants", separatorVariants),
			Demonstrate("Sizes", separatorSizes),
			Demonstrate("With a label", labelledSeparator),
			Demonstrate("Vertical", verticalSeparator),
		},
		Parts: []AnatomyPart{
			Anatomy("Separator", "hr", "The line; a div holding the lines and the label when labelled."),
			Anatomy("line", "span", "Each line either side of a label; hidden from assistive technology."),
			Anatomy("label", "span", "The text in the middle of a labelled separator."),
		},
		Accessibility: []string{
			"A plain separator is an hr, announced as a separator; a vertical one adds aria-orientation=\"vertical\".",
			"A labelled separator reads as its label alone: its lines are decoration and are hidden.",
		},
	})
}

func basicSeparator() IsComponent {
	return Separator()
}

func separatorBetweenContent() IsComponent {
	return Stack(
		Text("Your order has shipped."),
		Separator(),
		Text("It should arrive on Thursday."),
	).Gap(3)
}

func separatorVariants() IsComponent {
	return Stack(
		Separator().VariantSolid(),
		Separator().VariantDashed(),
		Separator().VariantDotted(),
	).Gap(4)
}

func separatorSizes() IsComponent {
	return Stack(
		Separator().SizeExtraSmall(),
		Separator().SizeSmall(),
		Separator().SizeMedium(),
		Separator().SizeLarge(),
	).Gap(4)
}

func labelledSeparator() IsComponent {
	return Stack(
		LayoutTile("Continue with email"),
		Separator().Label(Text("or")),
		LayoutTile("Continue with a passkey"),
	).Gap(3)
}

func verticalSeparator() IsComponent {
	return HStack(
		Text("Blog"),
		Separator().OrientationVertical(),
		Text("Docs"),
		Separator().OrientationVertical(),
		Text("Source"),
	).Gap(3).Component().H(6)
}
