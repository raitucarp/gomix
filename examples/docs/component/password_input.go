package component

func init() {
	Register(ComponentPage{
		Name:        "PasswordInput",
		Summary:     "A password field with a button that shows or hides what was typed, and an optional strength meter.",
		AlsoKnownAs: []string{"Reveal password", "Secret input"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPasswordInput),
			Demonstrate("Strength meter", passwordStrength),
			Demonstrate("Variants", passwordInputVariants),
			Demonstrate("Sizes", passwordInputSizes),
			Demonstrate("Shown at first", visiblePasswordInput),
			Demonstrate("States", passwordInputStates),
		},
		Parts: []AnatomyPart{
			Anatomy("PasswordInput", "div", "Holds the field and, when asked for, the strength meter."),
			Anatomy("Control", "div", "Wraps the field and the toggle."),
			Anatomy("Input", "input", "The native password field; it carries the name and submits the password."),
			Anatomy("Visibility toggle", "button", "Shows or hides the password, with an eye or an eye with a slash."),
			Anatomy("Strength", "div", "A meter from 0 to 4 and a word for how strong the password is."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves from the field to the visibility toggle."),
			Keystroke("Enter, Space", "On the toggle, shows or hides the password."),
		},
		Accessibility: []string{
			"The toggle is a button labelled \"Show password\" (or ToggleLabel) whose aria-pressed says whether the password shows.",
			"Without JavaScript the toggle and the meter stay hidden and the field is a plain password input.",
			"The strength word lives in a polite live region, so it is announced as the password changes.",
			"AutoCompleteNewPassword lets password managers offer a generated password; AutoCompleteCurrentPassword fills a saved one.",
		},
	})
}

func basicPasswordInput() IsComponent {
	return PasswordInput().Name("password").Placeholder("Your password").AutoCompleteCurrentPassword()
}

func passwordStrength() IsComponent {
	return PasswordInput().
		Name("new-password").
		Placeholder("Choose a password").
		AutoCompleteNewPassword().
		MinimumLength(8).
		Strength()
}

func passwordInputVariants() IsComponent {
	return Div(
		PasswordInput().Placeholder("Outline").VariantOutline(),
		PasswordInput().Placeholder("Subtle").VariantSubtle(),
		PasswordInput().Placeholder("Flushed").VariantFlushed(),
	).Element().Style(CssGrid(), Gap(4), MaxWSm())
}

func passwordInputSizes() IsComponent {
	return Div(
		PasswordInput().Placeholder("Extra small").SizeExtraSmall(),
		PasswordInput().Placeholder("Small").SizeSmall(),
		PasswordInput().Placeholder("Medium").SizeMedium(),
		PasswordInput().Placeholder("Large").SizeLarge(),
	).Element().Style(CssGrid(), Gap(4), MaxWSm())
}

func visiblePasswordInput() IsComponent {
	return PasswordInput().Name("wifi-key").Placeholder("Network key").DefaultVisible().ToggleLabel("Show network key")
}

func passwordInputStates() IsComponent {
	return Div(
		PasswordInput().Placeholder("Invalid").Invalid(),
		PasswordInput().Placeholder("Disabled").Disabled(),
		PasswordInput().Placeholder("Read only").ReadOnly(),
	).Element().Style(CssGrid(), Gap(4), MaxWSm())
}
