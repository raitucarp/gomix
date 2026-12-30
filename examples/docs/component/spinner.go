package component

func init() {
	Register(ComponentPage{
		Name:        "Spinner",
		Summary:     "A turning ring that shows something is loading.",
		AlsoKnownAs: []string{"Loader", "Loading indicator", "Busy indicator"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSpinner),
			Demonstrate("Sizes", spinnerSizes),
			Demonstrate("Palettes", spinnerPalettes),
			Demonstrate("Sized by its text", inheritedSpinner),
		},
		Parts: []AnatomyPart{
			Anatomy("Spinner", "span", "The ring, with the status role and a label."),
		},
		Accessibility: []string{
			"The spinner has the status role and is labelled \"Loading\"; Label says what is loading.",
			"Spinners inside other components, such as a loading button, are hidden: the component tells it is busy.",
		},
	})
}

func basicSpinner() IsComponent {
	return Spinner()
}

func spinnerSizes() IsComponent {
	return HStack(
		Spinner().SizeExtraSmall(),
		Spinner().SizeSmall(),
		Spinner().SizeMedium(),
		Spinner().SizeLarge(),
		Spinner().SizeExtraLarge(),
	).Gap(4)
}

func spinnerPalettes() IsComponent {
	return HStack(
		Spinner().PaletteBlue(),
		Spinner().PaletteGreen(),
		Spinner().PaletteRed(),
		Spinner().PalettePurple(),
	).Gap(4)
}

func inheritedSpinner() IsComponent {
	return StyledText(Spinner().SizeInherit().Label("Loading results"), Text(" Loading results…")).SizeExtraLarge()
}
