package component

func init() {
	Register(ComponentPage{
		Name:        "ProgressCircle",
		Summary:     "A ring that fills as a task gets done.",
		AlsoKnownAs: []string{"Circular progress", "Progress ring"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicProgressCircle),
			Demonstrate("With value text", progressCircleWithValue),
			Demonstrate("With a label", labelledProgressCircle),
			Demonstrate("Indeterminate", indeterminateProgressCircle),
			Demonstrate("Sizes", progressCircleSizes),
			Demonstrate("Palettes and rounded ends", progressCirclePalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("ProgressCircle", "div", "Holds the ring and the label."),
			Anatomy("Circle", "div", "The progressbar, with the value in ARIA attributes."),
			Anatomy("Ring", "svg", "The track and the range drawn over it."),
			Anatomy("ProgressCircleValueText", "span", "The value inside the ring."),
			Anatomy("ProgressCircleLabel", "span", "What the ring measures; it names the progressbar."),
		},
		Accessibility: []string{
			"The ring has the progressbar role with aria-valuenow, aria-valuemin and aria-valuemax; without a value it has no aria-valuenow, which marks it indeterminate.",
			"The drawing is hidden from assistive technology; a label or AriaLabel names the progressbar.",
		},
	})
}

func basicProgressCircle() IsComponent {
	return ProgressCircle().Value(70).AriaLabel("Upload")
}

func progressCircleWithValue() IsComponent {
	return ProgressCircle(ProgressCircleValueText()).Value(42).SizeLarge().AriaLabel("Upload")
}

func labelledProgressCircle() IsComponent {
	return ProgressCircle(ProgressCircleLabel(Text("Profile complete"))).Value(80).PaletteGreen()
}

func indeterminateProgressCircle() IsComponent {
	return ProgressCircle().AriaLabel("Loading").PaletteBlue()
}

func progressCircleSizes() IsComponent {
	return Div(
		ProgressCircle().Value(60).SizeExtraSmall().AriaLabel("Extra small"),
		ProgressCircle().Value(60).SizeSmall().AriaLabel("Small"),
		ProgressCircle(ProgressCircleValueText()).Value(60).SizeMedium().AriaLabel("Medium"),
		ProgressCircle(ProgressCircleValueText()).Value(60).SizeLarge().AriaLabel("Large"),
		ProgressCircle(ProgressCircleValueText()).Value(60).SizeExtraLarge().AriaLabel("Extra large"),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}

func progressCirclePalettes() IsComponent {
	return Div(
		ProgressCircle().Value(30).PaletteRed().Rounded().AriaLabel("Red"),
		ProgressCircle().Value(55).PaletteOrange().Rounded().AriaLabel("Orange"),
		ProgressCircle().Value(80).PaletteTeal().Rounded().AriaLabel("Teal"),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
