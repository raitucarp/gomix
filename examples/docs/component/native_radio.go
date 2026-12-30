package component

func init() {
	Register(ComponentPage{
		Name:        "NativeRadio",
		Summary:     "The browser's own radio button, drawn by the platform and tinted by a palette.",
		AlsoKnownAs: []string{"Radio input", "Plain radio button"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicNativeRadio),
			Demonstrate("A group", nativeRadioGroup),
			Demonstrate("States", nativeRadioStates),
			Demonstrate("Palettes", nativeRadioPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("NativeRadio", "input", "The native radio button, of type radio."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves into the group, to its checked radio button."),
			Keystroke("Arrow keys", "Check the previous or next radio button of the group."),
		},
		Accessibility: []string{
			"Radio buttons with the same name form a group: one of them is checked at a time.",
			"Put the group in a Fieldset with a legend, so screen readers announce what the choice is about.",
			"For radio buttons drawn by gomix, use Radio.",
		},
	})
}

func basicNativeRadio() IsComponent {
	return NativeRadio().Name("plan").Value("monthly").Checked()
}

func nativeRadioGroup() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Shipping")),
		FieldsetContent(
			NativeRadioChoice("Standard, 3 to 5 days", NativeRadio().Name("shipping").Value("standard").Checked()),
			NativeRadioChoice("Express, next day", NativeRadio().Name("shipping").Value("express")),
			NativeRadioChoice("Same day (unavailable)", NativeRadio().Name("shipping").Value("same-day").Disabled()),
		),
	)
}

// NativeRadioChoice labels a native radio button with its text, so a click
// on the text checks it.
func NativeRadioChoice(label string, radio *NativeRadioRootComponent) IsComponent {
	return StyledText(radio, Text(label)).AsLabel().Component().InlineFlex().ItemsCenter().Gap(2).CursorPointer()
}

func nativeRadioStates() IsComponent {
	return HStack(
		NativeRadio().Name("states-unchecked"),
		NativeRadio().Name("states-checked").Checked(),
		NativeRadio().Name("states-disabled").Disabled(),
		NativeRadio().Name("states-checked-disabled").Checked().Disabled(),
	).Gap(4)
}

func nativeRadioPalettes() IsComponent {
	return HStack(
		NativeRadio().Name("palette-default").Checked(),
		NativeRadio().Name("palette-green").Checked().PaletteGreen(),
		NativeRadio().Name("palette-purple").Checked().PalettePurple(),
		NativeRadio().Name("palette-orange").Checked().PaletteOrange(),
	).Gap(4)
}
