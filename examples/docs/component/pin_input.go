package component

func init() {
	Register(ComponentPage{
		Name:        "PinInput",
		Summary:     "A row of one-character cells for a PIN or a one-time code, that fills itself from a paste or from the code a phone receives.",
		AlsoKnownAs: []string{"OTP input", "Verification code input", "Segmented input"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPinInput),
			Demonstrate("One-time code", oneTimeCodePinInput),
			Demonstrate("Masked", maskedPinInput),
			Demonstrate("Letters and digits", alphanumericPinInput),
			Demonstrate("Attached cells", attachedPinInput),
			Demonstrate("Variants", pinInputVariants),
			Demonstrate("Sizes", pinInputSizes),
			Demonstrate("States", pinInputStates),
		},
		Parts: []AnatomyPart{
			Anatomy("PinInput", "div", "Holds the cells, as a group named by Label."),
			Anatomy("Input", "input", "One cell for one character; every cell shares the name, so the form receives the code without JavaScript too."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Any accepted character", "Fills the cell and moves to the next one."),
			Keystroke("Backspace", "Clears the cell, or the one before it when empty, and moves back."),
			Keystroke("Delete", "Clears the cell."),
			Keystroke("Arrow Left, Arrow Right", "Moves to the previous or next cell."),
			Keystroke("Home, End", "Moves to the first or last cell."),
			Keystroke("Ctrl + V", "Pastes a whole code across the cells."),
		},
		Accessibility: []string{
			"The cells form a group named by Label, and each cell is labelled with its position, such as \"Digit 2 of 6\".",
			"OneTimeCode sets autocomplete=\"one-time-code\" so phones offer the code from a text message, which fills every cell.",
			"With JavaScript the code submits as one value from a hidden input; without it each cell submits its character under the same name.",
			"AutoSubmit submits the form once the last cell is filled.",
		},
	})
}

func basicPinInput() IsComponent {
	return PinInput().Name("pin").Label("PIN").Length(4)
}

func oneTimeCodePinInput() IsComponent {
	return PinInput().Name("code").Label("Verification code").Length(6).OneTimeCode()
}

func maskedPinInput() IsComponent {
	return PinInput().Name("card-pin").Label("Card PIN").Length(4).Mask()
}

func alphanumericPinInput() IsComponent {
	return PinInput().Name("voucher").Label("Voucher").Length(5).TypeAlphanumeric().Placeholder("_")
}

func attachedPinInput() IsComponent {
	return PinInput().Name("code").Label("Code").Length(6).Attached()
}

func pinInputVariants() IsComponent {
	return Div(
		PinInput().Label("Outline").VariantOutline(),
		PinInput().Label("Subtle").VariantSubtle(),
		PinInput().Label("Flushed").VariantFlushed(),
	).Element().Style(CssGrid(), Gap(4))
}

func pinInputSizes() IsComponent {
	return Div(
		PinInput().Label("Extra small").SizeExtraSmall(),
		PinInput().Label("Small").SizeSmall(),
		PinInput().Label("Medium").SizeMedium(),
		PinInput().Label("Large").SizeLarge(),
	).Element().Style(CssGrid(), Gap(4))
}

func pinInputStates() IsComponent {
	return Div(
		PinInput().Label("Invalid").DefaultValue("1234").Invalid(),
		PinInput().Label("Disabled").Disabled(),
		PinInput().Label("Read only").DefaultValue("4821").ReadOnly(),
	).Element().Style(CssGrid(), Gap(4))
}
