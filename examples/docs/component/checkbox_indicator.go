package component

func init() {
	Register(ComponentPage{
		Name:        "CheckboxIndicator",
		Summary:     "The box of a checkbox, drawn checked, indeterminate or empty, for custom checkboxes and selectable rows.",
		AlsoKnownAs: []string{"Checkmark", "Checkbox control"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCheckboxIndicator),
			Demonstrate("States", checkboxIndicatorStates),
			Demonstrate("Variants", checkboxIndicatorVariants),
			Demonstrate("Sizes", checkboxIndicatorSizes),
			Demonstrate("Palettes", checkboxIndicatorPalettes),
			Demonstrate("Filled", checkboxIndicatorFilled),
			Demonstrate("Drawing a native checkbox", checkboxIndicatorWithNativeCheckbox),
		},
		Parts: []AnatomyPart{
			Anatomy("CheckboxIndicator", "span", "The box; hidden from assistive technology, which reads the checkbox it draws."),
			Anatomy("Check glyph", "svg", "The tick, shown while checked."),
			Anatomy("Indeterminate glyph", "svg", "The dash, shown while indeterminate."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Checks or unchecks the native checkbox the checkbox indicator draws."),
		},
		Accessibility: []string{
			"The checkbox indicator is decorative: it is aria-hidden and never takes focus.",
			"Put it right after a visually hidden native checkbox and it follows that checkbox's checked, indeterminate, disabled and focus states, with no script.",
			"Otherwise, give the element that holds it the checkbox role and aria-checked, and set the matching state on the checkbox indicator.",
		},
	})
}

func basicCheckboxIndicator() IsComponent {
	return CheckboxIndicator().Checked()
}

func checkboxIndicatorStates() IsComponent {
	return checkboxIndicatorRow(
		CheckboxIndicator(),
		CheckboxIndicator().Checked(),
		CheckboxIndicator().Indeterminate(),
		CheckboxIndicator().Checked().Disabled(),
		CheckboxIndicator().Disabled(),
	)
}

func checkboxIndicatorVariants() IsComponent {
	return Div(
		checkboxIndicatorRow(CheckboxIndicator().VariantSolid(), CheckboxIndicator().VariantSolid().Checked(), CheckboxIndicator().VariantSolid().Indeterminate()),
		checkboxIndicatorRow(CheckboxIndicator().VariantOutline(), CheckboxIndicator().VariantOutline().Checked(), CheckboxIndicator().VariantOutline().Indeterminate()),
		checkboxIndicatorRow(CheckboxIndicator().VariantSubtle(), CheckboxIndicator().VariantSubtle().Checked(), CheckboxIndicator().VariantSubtle().Indeterminate()),
		checkboxIndicatorRow(CheckboxIndicator().VariantPlain(), CheckboxIndicator().VariantPlain().Checked(), CheckboxIndicator().VariantPlain().Indeterminate()),
		checkboxIndicatorRow(CheckboxIndicator().VariantInverted(), CheckboxIndicator().VariantInverted().Checked(), CheckboxIndicator().VariantInverted().Indeterminate()),
	).Element().Style(CssGrid(), Gap(3))
}

func checkboxIndicatorSizes() IsComponent {
	return checkboxIndicatorRow(
		CheckboxIndicator().Checked().SizeExtraSmall(),
		CheckboxIndicator().Checked().SizeSmall(),
		CheckboxIndicator().Checked().SizeMedium(),
		CheckboxIndicator().Checked().SizeLarge(),
	)
}

func checkboxIndicatorPalettes() IsComponent {
	return checkboxIndicatorRow(
		CheckboxIndicator().Checked().PaletteGray(),
		CheckboxIndicator().Checked().PaletteBlue(),
		CheckboxIndicator().Checked().PaletteGreen(),
		CheckboxIndicator().Checked().PaletteRed(),
		CheckboxIndicator().Checked().PalettePurple(),
		CheckboxIndicator().Checked().PaletteOrange(),
	)
}

func checkboxIndicatorFilled() IsComponent {
	return checkboxIndicatorRow(
		CheckboxIndicator().Filled(),
		CheckboxIndicator().Filled().VariantOutline().Checked(),
	).Style(BgColor(TokenSurfaceTint), Px(3), Py(3), RoundedMd())
}

func checkboxIndicatorWithNativeCheckbox() IsComponent {
	return Div(
		checkboxIndicatorChoice("Email me updates", HtmlInput().Type(CheckboxInputType).Checked()),
		checkboxIndicatorChoice("Text me updates", HtmlInput().Type(CheckboxInputType)),
		checkboxIndicatorChoice("Call me (unavailable)", HtmlInput().Type(CheckboxInputType).Disabled()),
	).Element().Style(CssGrid(), Gap(2))
}

// checkboxIndicatorChoice labels a native checkbox, hidden from sight and drawn
// by the checkbox indicator right after it.
func checkboxIndicatorChoice(label string, checkbox IsComponent) IsComponent {
	return Label(VisuallyHiddenOf(checkbox)).Element().
		Children(CheckboxIndicator(), Text(label)).
		Style(InlineFlex(), ItemsCenter(), Gap(2), CursorPointer())
}

// checkboxIndicatorRow lines checkbox indicators up.
func checkboxIndicatorRow(marks ...IsElement) *HtmlElement {
	return Div(marks...).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}
