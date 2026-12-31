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
	return HStack(
		CheckboxIndicator(),
		CheckboxIndicator().Checked(),
		CheckboxIndicator().Indeterminate(),
		CheckboxIndicator().Checked().Disabled(),
		CheckboxIndicator().Disabled(),
	).Gap(3)
}

func checkboxIndicatorVariants() IsComponent {
	return Stack(
		HStack(CheckboxIndicator().VariantSolid(), CheckboxIndicator().VariantSolid().Checked(), CheckboxIndicator().VariantSolid().Indeterminate()).Gap(3),
		HStack(CheckboxIndicator().VariantOutline(), CheckboxIndicator().VariantOutline().Checked(), CheckboxIndicator().VariantOutline().Indeterminate()).Gap(3),
		HStack(CheckboxIndicator().VariantSubtle(), CheckboxIndicator().VariantSubtle().Checked(), CheckboxIndicator().VariantSubtle().Indeterminate()).Gap(3),
		HStack(CheckboxIndicator().VariantPlain(), CheckboxIndicator().VariantPlain().Checked(), CheckboxIndicator().VariantPlain().Indeterminate()).Gap(3),
		HStack(CheckboxIndicator().VariantInverted(), CheckboxIndicator().VariantInverted().Checked(), CheckboxIndicator().VariantInverted().Indeterminate()).Gap(3),
	).Gap(3)
}

func checkboxIndicatorSizes() IsComponent {
	return HStack(
		CheckboxIndicator().Checked().SizeExtraSmall(),
		CheckboxIndicator().Checked().SizeSmall(),
		CheckboxIndicator().Checked().SizeMedium(),
		CheckboxIndicator().Checked().SizeLarge(),
	).Gap(3)
}

func checkboxIndicatorPalettes() IsComponent {
	return HStack(
		CheckboxIndicator().Checked().PaletteGray(),
		CheckboxIndicator().Checked().PaletteBlue(),
		CheckboxIndicator().Checked().PaletteGreen(),
		CheckboxIndicator().Checked().PaletteRed(),
		CheckboxIndicator().Checked().PalettePurple(),
		CheckboxIndicator().Checked().PaletteOrange(),
	).Gap(3)
}

func checkboxIndicatorFilled() IsComponent {
	return HStack(
		CheckboxIndicator().Filled(),
		CheckboxIndicator().Filled().VariantOutline().Checked(),
	).Gap(3).Component().BgColor(TokenSurfaceTint).Px(3).Py(3).RoundedMd()
}

func checkboxIndicatorWithNativeCheckbox() IsComponent {
	return Stack(
		CheckboxIndicatorChoice("Email me updates", NativeCheckbox().Checked()),
		CheckboxIndicatorChoice("Text me updates", NativeCheckbox()),
		CheckboxIndicatorChoice("Call me (unavailable)", NativeCheckbox().Disabled()),
	).Gap(2)
}

// CheckboxIndicatorChoice labels a native checkbox, hidden from sight and
// drawn by the checkbox indicator right after it.
func CheckboxIndicatorChoice(label string, checkbox IsComponent) IsComponent {
	return StyledText(VisuallyHiddenOf(checkbox), CheckboxIndicator(), Text(label)).AsLabel().
		Component().InlineFlex().ItemsCenter().Gap(2).CursorPointer()
}
