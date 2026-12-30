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
	return radioIndicatorRow(
		RadioIndicator(),
		RadioIndicator().Checked(),
		RadioIndicator().Checked().Disabled(),
		RadioIndicator().Disabled(),
	)
}

func radioIndicatorVariants() IsComponent {
	return Div(
		radioIndicatorRow(RadioIndicator().VariantSolid(), RadioIndicator().VariantSolid().Checked()),
		radioIndicatorRow(RadioIndicator().VariantSubtle(), RadioIndicator().VariantSubtle().Checked()),
		radioIndicatorRow(RadioIndicator().VariantOutline(), RadioIndicator().VariantOutline().Checked()),
		radioIndicatorRow(RadioIndicator().VariantInverted(), RadioIndicator().VariantInverted().Checked()),
	).Element().Style(CssGrid(), Gap(3))
}

func radioIndicatorSizes() IsComponent {
	return radioIndicatorRow(
		RadioIndicator().Checked().SizeExtraSmall(),
		RadioIndicator().Checked().SizeSmall(),
		RadioIndicator().Checked().SizeMedium(),
		RadioIndicator().Checked().SizeLarge(),
	)
}

func radioIndicatorPalettes() IsComponent {
	return radioIndicatorRow(
		RadioIndicator().Checked().PaletteGray(),
		RadioIndicator().Checked().PaletteBlue(),
		RadioIndicator().Checked().PaletteGreen(),
		RadioIndicator().Checked().PaletteRed(),
		RadioIndicator().Checked().PalettePurple(),
		RadioIndicator().Checked().PaletteOrange(),
	)
}

func radioIndicatorFilled() IsComponent {
	return radioIndicatorRow(
		RadioIndicator().Filled(),
		RadioIndicator().Filled().VariantOutline().Checked(),
	).Style(BgColor(TokenSurfaceTint), Px(3), Py(3), RoundedMd())
}

func radioIndicatorWithNativeRadios() IsComponent {
	return Div(
		radioIndicatorChoice("Standard shipping", HtmlInput().Type(RadioInputType).Name("shipping").Checked()),
		radioIndicatorChoice("Express shipping", HtmlInput().Type(RadioInputType).Name("shipping")),
		radioIndicatorChoice("Same day (unavailable)", HtmlInput().Type(RadioInputType).Name("shipping").Disabled()),
	).Element().Style(CssGrid(), Gap(2))
}

// radioIndicatorChoice labels a native radio button, hidden from sight and
// drawn by the radio indicator right after it.
func radioIndicatorChoice(label string, radio IsComponent) IsComponent {
	return Label(VisuallyHiddenOf(radio)).Element().
		Children(RadioIndicator(), Text(label)).
		Style(InlineFlex(), ItemsCenter(), Gap(2), CursorPointer())
}

// radioIndicatorRow lines radio indicators up.
func radioIndicatorRow(marks ...IsElement) *HtmlElement {
	return Div(marks...).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}
