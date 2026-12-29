package component

func init() {
	Register(ComponentPage{
		Name:        "Radiomark",
		Summary:     "The circle of a radio button, drawn selected or empty, for custom radio groups and selectable cards.",
		AlsoKnownAs: []string{"Radio indicator", "Radio control"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicRadiomark),
			Demonstrate("States", radiomarkStates),
			Demonstrate("Variants", radiomarkVariants),
			Demonstrate("Sizes", radiomarkSizes),
			Demonstrate("Palettes", radiomarkPalettes),
			Demonstrate("Filled", radiomarkFilled),
			Demonstrate("Drawing native radio buttons", radiomarkWithNativeRadios),
		},
		Parts: []AnatomyPart{
			Anatomy("Radiomark", "span", "The circle; hidden from assistive technology, which reads the radio button it draws."),
			Anatomy("Dot", "span", "The inner dot, shown while selected."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow keys", "Select the next or previous native radio button of the group the radiomarks draw."),
			Keystroke("Space", "Selects the focused radio button."),
		},
		Accessibility: []string{
			"The radiomark is decorative: it is aria-hidden and never takes focus.",
			"Put it right after a visually hidden native radio button and it follows that button's checked, disabled and focus states, with no script.",
		},
	})
}

func basicRadiomark() IsComponent {
	return Radiomark().Checked()
}

func radiomarkStates() IsComponent {
	return radiomarkRow(
		Radiomark(),
		Radiomark().Checked(),
		Radiomark().Checked().Disabled(),
		Radiomark().Disabled(),
	)
}

func radiomarkVariants() IsComponent {
	return Div(
		radiomarkRow(Radiomark().VariantSolid(), Radiomark().VariantSolid().Checked()),
		radiomarkRow(Radiomark().VariantSubtle(), Radiomark().VariantSubtle().Checked()),
		radiomarkRow(Radiomark().VariantOutline(), Radiomark().VariantOutline().Checked()),
		radiomarkRow(Radiomark().VariantInverted(), Radiomark().VariantInverted().Checked()),
	).Element().Style(CssGrid(), Gap(3))
}

func radiomarkSizes() IsComponent {
	return radiomarkRow(
		Radiomark().Checked().SizeExtraSmall(),
		Radiomark().Checked().SizeSmall(),
		Radiomark().Checked().SizeMedium(),
		Radiomark().Checked().SizeLarge(),
	)
}

func radiomarkPalettes() IsComponent {
	return radiomarkRow(
		Radiomark().Checked().PaletteGray(),
		Radiomark().Checked().PaletteBlue(),
		Radiomark().Checked().PaletteGreen(),
		Radiomark().Checked().PaletteRed(),
		Radiomark().Checked().PalettePurple(),
		Radiomark().Checked().PaletteOrange(),
	)
}

func radiomarkFilled() IsComponent {
	return radiomarkRow(
		Radiomark().Filled(),
		Radiomark().Filled().VariantOutline().Checked(),
	).Style(BgColor(TokenBgMuted), Px(3), Py(3), RoundedMd())
}

func radiomarkWithNativeRadios() IsComponent {
	return Div(
		radiomarkChoice("Standard shipping", HtmlInput().Type(RadioInputType).Name("shipping").Checked()),
		radiomarkChoice("Express shipping", HtmlInput().Type(RadioInputType).Name("shipping")),
		radiomarkChoice("Same day (unavailable)", HtmlInput().Type(RadioInputType).Name("shipping").Disabled()),
	).Element().Style(CssGrid(), Gap(2))
}

// radiomarkChoice labels a native radio button, hidden from sight and
// drawn by the radiomark right after it.
func radiomarkChoice(label string, radio IsComponent) IsComponent {
	return Label(VisuallyHiddenOf(radio)).Element().
		Children(Radiomark(), Text(label)).
		Style(InlineFlex(), ItemsCenter(), Gap(2), CursorPointer())
}

// radiomarkRow lines radiomarks up.
func radiomarkRow(marks ...IsElement) *HtmlElement {
	return Div(marks...).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}
