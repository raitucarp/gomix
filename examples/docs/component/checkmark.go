package component

func init() {
	Register(ComponentPage{
		Name:        "Checkmark",
		Summary:     "The box of a checkbox, drawn checked, indeterminate or empty, for custom checkboxes and selectable rows.",
		AlsoKnownAs: []string{"Checkbox indicator", "Checkbox control"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCheckmark),
			Demonstrate("States", checkmarkStates),
			Demonstrate("Variants", checkmarkVariants),
			Demonstrate("Sizes", checkmarkSizes),
			Demonstrate("Palettes", checkmarkPalettes),
			Demonstrate("Filled", checkmarkFilled),
			Demonstrate("Drawing a native checkbox", checkmarkWithNativeCheckbox),
		},
		Parts: []AnatomyPart{
			Anatomy("Checkmark", "span", "The box; hidden from assistive technology, which reads the checkbox it draws."),
			Anatomy("Check glyph", "svg", "The tick, shown while checked."),
			Anatomy("Indeterminate glyph", "svg", "The dash, shown while indeterminate."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Checks or unchecks the native checkbox the checkmark draws."),
		},
		Accessibility: []string{
			"The checkmark is decorative: it is aria-hidden and never takes focus.",
			"Put it right after a visually hidden native checkbox and it follows that checkbox's checked, indeterminate, disabled and focus states, with no script.",
			"Otherwise, give the element that holds it the checkbox role and aria-checked, and set the matching state on the checkmark.",
		},
	})
}

func basicCheckmark() IsComponent {
	return Checkmark().Checked()
}

func checkmarkStates() IsComponent {
	return checkmarkRow(
		Checkmark(),
		Checkmark().Checked(),
		Checkmark().Indeterminate(),
		Checkmark().Checked().Disabled(),
		Checkmark().Disabled(),
	)
}

func checkmarkVariants() IsComponent {
	return Div(
		checkmarkRow(Checkmark().VariantSolid(), Checkmark().VariantSolid().Checked(), Checkmark().VariantSolid().Indeterminate()),
		checkmarkRow(Checkmark().VariantOutline(), Checkmark().VariantOutline().Checked(), Checkmark().VariantOutline().Indeterminate()),
		checkmarkRow(Checkmark().VariantSubtle(), Checkmark().VariantSubtle().Checked(), Checkmark().VariantSubtle().Indeterminate()),
		checkmarkRow(Checkmark().VariantPlain(), Checkmark().VariantPlain().Checked(), Checkmark().VariantPlain().Indeterminate()),
		checkmarkRow(Checkmark().VariantInverted(), Checkmark().VariantInverted().Checked(), Checkmark().VariantInverted().Indeterminate()),
	).Element().Style(CssGrid(), Gap(3))
}

func checkmarkSizes() IsComponent {
	return checkmarkRow(
		Checkmark().Checked().SizeExtraSmall(),
		Checkmark().Checked().SizeSmall(),
		Checkmark().Checked().SizeMedium(),
		Checkmark().Checked().SizeLarge(),
	)
}

func checkmarkPalettes() IsComponent {
	return checkmarkRow(
		Checkmark().Checked().PaletteGray(),
		Checkmark().Checked().PaletteBlue(),
		Checkmark().Checked().PaletteGreen(),
		Checkmark().Checked().PaletteRed(),
		Checkmark().Checked().PalettePurple(),
		Checkmark().Checked().PaletteOrange(),
	)
}

func checkmarkFilled() IsComponent {
	return checkmarkRow(
		Checkmark().Filled(),
		Checkmark().Filled().VariantOutline().Checked(),
	).Style(BgColor(TokenBgMuted), Px(3), Py(3), RoundedMd())
}

func checkmarkWithNativeCheckbox() IsComponent {
	return Div(
		checkmarkChoice("Email me updates", HtmlInput().Type(CheckboxInputType).Checked()),
		checkmarkChoice("Text me updates", HtmlInput().Type(CheckboxInputType)),
		checkmarkChoice("Call me (unavailable)", HtmlInput().Type(CheckboxInputType).Disabled()),
	).Element().Style(CssGrid(), Gap(2))
}

// checkmarkChoice labels a native checkbox, hidden from sight and drawn
// by the checkmark right after it.
func checkmarkChoice(label string, checkbox IsComponent) IsComponent {
	return Label(VisuallyHiddenOf(checkbox)).Element().
		Children(Checkmark(), Text(label)).
		Style(InlineFlex(), ItemsCenter(), Gap(2), CursorPointer())
}

// checkmarkRow lines checkmarks up.
func checkmarkRow(marks ...IsElement) *HtmlElement {
	return Div(marks...).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}
