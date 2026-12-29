package component

func init() {
	Register(ComponentPage{
		Name:        "Progress",
		Summary:     "A bar that fills as a task gets done.",
		AlsoKnownAs: []string{"Progress bar", "Linear progress"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicProgress),
			Demonstrate("With a label and value", labelledProgress),
			Demonstrate("Indeterminate", indeterminateProgress),
			Demonstrate("Sizes", progressSizes),
			Demonstrate("Variants and shapes", progressLooks),
			Demonstrate("Striped and animated", stripedProgress),
			Demonstrate("Custom value text", customProgressValue),
		},
		Parts: []AnatomyPart{
			Anatomy("Progress", "div", "Holds the label, the value text and the bar."),
			Anatomy("ProgressLabel", "span", "What the bar measures; it names the bar."),
			Anatomy("ProgressValueText", "span", "The value, as a percentage unless given text."),
			Anatomy("Track", "progress", "The native progress element, filled to the value."),
		},
		Accessibility: []string{
			"The bar is a native progress element, announced as a progress bar with its value.",
			"A label names the bar through aria-labelledby; without one, give it an AriaLabel.",
			"Without a value the bar is indeterminate: it is announced as busy, and its sweep stops when the reader asks for reduced motion.",
		},
	})
}

func basicProgress() IsComponent {
	return Progress().Value(40).AriaLabel("Upload")
}

func labelledProgress() IsComponent {
	return Progress(ProgressLabel(Text("Uploading photos")), ProgressValueText()).Value(64)
}

func indeterminateProgress() IsComponent {
	return Progress(ProgressLabel(Text("Connecting"))).PaletteBlue()
}

func progressSizes() IsComponent {
	return Div(
		Progress().Value(30).SizeExtraSmall().AriaLabel("Extra small"),
		Progress().Value(45).SizeSmall().AriaLabel("Small"),
		Progress().Value(60).SizeMedium().AriaLabel("Medium"),
		Progress().Value(75).SizeLarge().AriaLabel("Large"),
		Progress().Value(90).SizeExtraLarge().AriaLabel("Extra large"),
	).Element().Style(CssGrid(), Gap(4))
}

func progressLooks() IsComponent {
	return Div(
		Progress().Value(50).VariantOutline().ShapeSquare().AriaLabel("Outline, square"),
		Progress().Value(50).VariantSubtle().ShapeRounded().PaletteTeal().AriaLabel("Subtle, rounded"),
		Progress().Value(50).VariantSubtle().ShapeFull().PalettePurple().AriaLabel("Subtle, full"),
	).Element().Style(CssGrid(), Gap(4))
}

func stripedProgress() IsComponent {
	return Div(
		Progress().Value(55).Striped().SizeLarge().AriaLabel("Striped"),
		Progress().Value(70).Animated().SizeLarge().PaletteGreen().AriaLabel("Animated"),
	).Element().Style(CssGrid(), Gap(4))
}

func customProgressValue() IsComponent {
	return Progress(ProgressLabel(Text("Lessons")), ProgressValueText(Text("3 of 8"))).Max(8).Value(3).PaletteOrange()
}
