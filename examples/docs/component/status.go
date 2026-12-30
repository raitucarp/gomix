package component

func init() {
	Register(ComponentPage{
		Name:        "Status",
		Summary:     "A coloured dot beside a label that tells the state of something.",
		AlsoKnownAs: []string{"Status indicator", "Status dot"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicStatus),
			Demonstrate("Palettes", statusPalettes),
			Demonstrate("Sizes", statusSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Status", "div", "Holds the dot and the label."),
			Anatomy("Indicator", "span", "The dot, hidden from assistive technology."),
		},
		Accessibility: []string{
			"The colour of the dot is decoration: the label carries the state, so it reads the same without colour.",
		},
	})
}

func basicStatus() IsComponent {
	return Status(Text("Online")).PaletteGreen()
}

func statusPalettes() IsComponent {
	return Stack(
		Status(Text("Running")).PaletteGreen(),
		Status(Text("Degraded")).PaletteOrange(),
		Status(Text("Down")).PaletteRed(),
		Status(Text("Paused")).PaletteGray(),
		Status(Text("Deploying")).PaletteBlue(),
	).Gap(2)
}

func statusSizes() IsComponent {
	return Stack(
		Status(Text("Small")).SizeSmall().PaletteGreen(),
		Status(Text("Medium")).SizeMedium().PaletteGreen(),
		Status(Text("Large")).SizeLarge().PaletteGreen(),
	).Gap(2)
}
