package component

func init() {
	Register(ComponentPage{
		Name:        "Switch",
		Summary:     "Turns a setting on or off at once, drawn as a thumb that slides along a track.",
		AlsoKnownAs: []string{"Toggle", "Toggle switch"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSwitch),
			Demonstrate("Variants", switchVariants),
			Demonstrate("Sizes", switchSizes),
			Demonstrate("Colours", switchPalettes),
			Demonstrate("States", switchStates),
			Demonstrate("Settings list", switchSettings),
		},
		Parts: []AnatomyPart{
			Anatomy("Switch", "label", "Holds the track and its label; clicking anywhere on it flips the switch."),
			Anatomy("control", "span", "The track, over a native checkbox input with role switch."),
			Anatomy("thumb", "span", "The knob, at the end of the track while on."),
			Anatomy("label", "span", "The text after the track."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Flips the focused switch."),
			Keystroke("Tab", "Moves focus to the next switch."),
		},
		Accessibility: []string{
			"The switch is a native checkbox with role switch: it is announced as a switch that is on or off, and submits its value with the form without script.",
			"In right-to-left text the thumb moves the other way.",
			"Use a switch for a setting that takes effect at once; use a checkbox for an option that is submitted later.",
		},
	})
}

func basicSwitch() IsComponent {
	return Switch(Text("Airplane mode")).Name("airplane")
}

func switchVariants() IsComponent {
	return Div(
		Switch(Text("Solid")).VariantSolid().Checked(),
		Switch(Text("Raised")).VariantRaised().Checked(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(8))
}

func switchSizes() IsComponent {
	return Div(
		Switch(Text("Extra small")).SizeExtraSmall().Checked(),
		Switch(Text("Small")).SizeSmall().Checked(),
		Switch(Text("Medium")).SizeMedium().Checked(),
		Switch(Text("Large")).SizeLarge().Checked(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(8))
}

func switchPalettes() IsComponent {
	return Div(
		Switch(Text("Blue")).PaletteBlue().Checked(),
		Switch(Text("Green")).PaletteGreen().Checked(),
		Switch(Text("Red")).PaletteRed().Checked(),
		Switch(Text("Purple")).PalettePurple().Checked(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(8))
}

func switchStates() IsComponent {
	return Div(
		Switch(Text("Invalid")).Invalid(),
		Switch(Text("Read-only")).ReadOnly().Checked(),
		Switch(Text("Disabled")).Disabled(),
		Switch(Text("Disabled and on")).Disabled().Checked(),
	).Element().Style(CssGrid(), Gap(3))
}

func switchSettings() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Privacy")),
		FieldsetContent(
			Field(
				FieldLabel(Text("Show my profile to everyone")),
				Switch().Name("public-profile").Checked(),
				FieldHelperText(Text("Otherwise only people you follow see it.")),
			).OrientationHorizontal(),
			Field(
				FieldLabel(Text("Share usage statistics")),
				Switch().Name("statistics"),
				FieldHelperText(Text("Anonymous counts that help us improve.")),
			).OrientationHorizontal(),
		),
	)
}
