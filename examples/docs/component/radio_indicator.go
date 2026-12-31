package component

func init() {
	Register(ComponentPage{
		Name:        "RadioIndicator",
		Summary:     "The circle of a radio button, drawn selected or empty, for custom radio groups and selectable cards.",
		AlsoKnownAs: []string{"Radiomark", "Radio control"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicRadioIndicator),
			Demonstrate("States", radioIndicatorStates),
			Demonstrate("Variants", radioIndicatorVariants),
			Demonstrate("Sizes", radioIndicatorSizes),
			Demonstrate("Palettes", radioIndicatorPalettes),
			Demonstrate("Filled", radioIndicatorFilled),
			Demonstrate("Drawing native radio buttons", radioIndicatorWithNativeRadios),
		},
		Parts: []AnatomyPart{
			Anatomy("RadioIndicator", "span", "The circle; hidden from assistive technology, which reads the radio button it draws."),
			Anatomy("Dot", "span", "The inner dot, shown while selected."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow keys", "Select the next or previous native radio button of the group the radio indicators draw."),
			Keystroke("Space", "Selects the focused radio button."),
		},
		Accessibility: []string{
			"The radio indicator is decorative: it is aria-hidden and never takes focus.",
			"Put it right after a visually hidden native radio button and it follows that button's checked, disabled and focus states, with no script.",
		},
	})
}

func basicRadioIndicator() IsComponent {
	return RadioIndicator().Checked()
}

func radioIndicatorStates() IsComponent {
	return RadioIndicatorRow(
		RadioIndicator(),
		RadioIndicator().Checked(),
		RadioIndicator().Checked().Disabled(),
		RadioIndicator().Disabled(),
	)
}

func radioIndicatorVariants() IsComponent {
	return Stack(
		RadioIndicatorRow(RadioIndicator().VariantSolid(), RadioIndicator().VariantSolid().Checked()),
		RadioIndicatorRow(RadioIndicator().VariantSubtle(), RadioIndicator().VariantSubtle().Checked()),
		RadioIndicatorRow(RadioIndicator().VariantOutline(), RadioIndicator().VariantOutline().Checked()),
		RadioIndicatorRow(RadioIndicator().VariantInverted(), RadioIndicator().VariantInverted().Checked()),
	).Gap(3)
}

func radioIndicatorSizes() IsComponent {
	return RadioIndicatorRow(
		RadioIndicator().Checked().SizeExtraSmall(),
		RadioIndicator().Checked().SizeSmall(),
		RadioIndicator().Checked().SizeMedium(),
		RadioIndicator().Checked().SizeLarge(),
	)
}

func radioIndicatorPalettes() IsComponent {
	return RadioIndicatorRow(
		RadioIndicator().Checked().PaletteGray(),
		RadioIndicator().Checked().PaletteBlue(),
		RadioIndicator().Checked().PaletteGreen(),
		RadioIndicator().Checked().PaletteRed(),
		RadioIndicator().Checked().PalettePurple(),
		RadioIndicator().Checked().PaletteOrange(),
	)
}

func radioIndicatorFilled() IsComponent {
	return RadioIndicatorRow(
		RadioIndicator().Filled(),
		RadioIndicator().Filled().VariantOutline().Checked(),
	).Component().BgColor(TokenSurfaceTint).Px(3).Py(3).RoundedMd()
}

func radioIndicatorWithNativeRadios() IsComponent {
	return Stack(
		RadioIndicatorChoice("Standard shipping", NativeRadio().Name("shipping").Checked()),
		RadioIndicatorChoice("Express shipping", NativeRadio().Name("shipping")),
		RadioIndicatorChoice("Same day (unavailable)", NativeRadio().Name("shipping").Disabled()),
	).Gap(2)
}

// RadioIndicatorChoice labels a native radio button, hidden from sight and
// drawn by the radio indicator right after it.
func RadioIndicatorChoice(label string, radio IsComponent) IsComponent {
	return StyledText(VisuallyHiddenOf(radio), RadioIndicator(), Text(label)).
		AsLabel().Component().InlineFlex().ItemsCenter().Gap(2).CursorPointer()
}

// RadioIndicatorRow lines radio indicators up.
func RadioIndicatorRow(indicators ...IsComponent) *StackRootComponent {
	return HStack(indicators...).Gap(3)
}
