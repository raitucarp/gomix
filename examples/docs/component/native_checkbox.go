package component

func init() {
	Register(ComponentPage{
		Name:        "NativeCheckbox",
		Summary:     "The browser's own checkbox, drawn by the platform and tinted by a palette.",
		AlsoKnownAs: []string{"Checkbox input", "Plain checkbox"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicNativeCheckbox),
			Demonstrate("States", nativeCheckboxStates),
			Demonstrate("Palettes", nativeCheckboxPalettes),
			Demonstrate("With a label", nativeCheckboxWithLabel),
		},
		Parts: []AnatomyPart{
			Anatomy("NativeCheckbox", "input", "The native checkbox, of type checkbox."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Checks or unchecks the focused checkbox."),
		},
		Accessibility: []string{
			"It is the platform's checkbox: focus, keyboard and form submission are the browser's own.",
			"Wrap it in a label with its text, or point a label at it, so clicking the text checks it too and screen readers announce the text.",
			"For a checkbox drawn by gomix, with a label part and states, use Checkbox.",
		},
	})
}

func basicNativeCheckbox() IsComponent {
	return NativeCheckbox().Name("terms").Value("accepted")
}

func nativeCheckboxStates() IsComponent {
	return HStack(
		NativeCheckbox(),
		NativeCheckbox().Checked(),
		NativeCheckbox().Disabled(),
		NativeCheckbox().Checked().Disabled(),
	).Gap(4)
}

func nativeCheckboxPalettes() IsComponent {
	return HStack(
		NativeCheckbox().Checked(),
		NativeCheckbox().Checked().PaletteGreen(),
		NativeCheckbox().Checked().PalettePurple(),
		NativeCheckbox().Checked().PaletteOrange(),
	).Gap(4)
}

func nativeCheckboxWithLabel() IsComponent {
	return StyledText(
		NativeCheckbox().Name("updates").Checked(),
		Text("Email me about new releases"),
	).AsLabel().Component().InlineFlex().ItemsCenter().Gap(2).CursorPointer()
}
