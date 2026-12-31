package component

func init() {
	Register(ComponentPage{
		Name:        "Radio",
		Summary:     "Lets the user pick exactly one of a short list of options.",
		AlsoKnownAs: []string{"Radio button", "Radio group", "Option button"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicRadioGroup),
			Demonstrate("Variants", radioVariants),
			Demonstrate("Sizes", radioSizes),
			Demonstrate("Horizontal", horizontalRadioGroup),
			Demonstrate("Disabled option", radioGroupWithDisabledOption),
			Demonstrate("States", radioGroupStates),
			Demonstrate("In a field", radioGroupInField),
		},
		Parts: []AnatomyPart{
			Anatomy("RadioGroup", "div", "Groups the radios under one name, so one is selected at a time; role radiogroup."),
			Anatomy("Radio", "label", "One option: the circle and its label."),
			Anatomy("control", "span", "The circle, over a native radio input that keeps focus, state and form value."),
			Anatomy("indicator", "svg", "The dot, shown while selected."),
			Anatomy("label", "span", "The text after the circle."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus into the group, to the selected radio, and out of it."),
			Keystroke("Arrow Down, Arrow Right", "Selects the next radio."),
			Keystroke("Arrow Up, Arrow Left", "Selects the previous radio."),
			Keystroke("Space", "Selects the focused radio."),
		},
		Accessibility: []string{
			"Each radio is a native input inside its label, and the group gives them one name: the browser keeps one selected, moves with the arrow keys and submits the value, without script.",
			"Without a Name the radios share a name derived from their values.",
			"Required, read-only and invalid are set on the group and on every input, so they are announced on each option.",
			"Name the group with the legend of a Fieldset or the label of a Field around it.",
		},
	})
}

// ShippingSpeedRadioGroup offers three shipping speeds; name names the group,
// so groups on one page do not share a selection.
func ShippingSpeedRadioGroup(name string) *RadioGroupComponent {
	return RadioGroup(
		Radio(Text("Standard, 5 to 7 days")).Value("standard"),
		Radio(Text("Express, 2 days")).Value("express"),
		Radio(Text("Overnight")).Value("overnight"),
	).Name(name).DefaultValue("standard")
}

func basicRadioGroup() IsComponent {
	return RadioGroup(
		Radio(Text("Standard, 5 to 7 days")).Value("standard"),
		Radio(Text("Express, 2 days")).Value("express"),
		Radio(Text("Overnight")).Value("overnight"),
	).Name("shipping").DefaultValue("standard")
}

func radioVariants() IsComponent {
	return Wrap(
		ShippingSpeedRadioGroup("shipping-solid").VariantSolid(),
		ShippingSpeedRadioGroup("shipping-outline").VariantOutline(),
		ShippingSpeedRadioGroup("shipping-subtle").VariantSubtle(),
	).Gap(10)
}

func radioSizes() IsComponent {
	return Wrap(
		ShippingSpeedRadioGroup("shipping-extra-small").SizeExtraSmall(),
		ShippingSpeedRadioGroup("shipping-small").SizeSmall(),
		ShippingSpeedRadioGroup("shipping-medium").SizeMedium(),
		ShippingSpeedRadioGroup("shipping-large").SizeLarge(),
	).Gap(10)
}

func horizontalRadioGroup() IsComponent {
	return RadioGroup(
		Radio(Text("Light")).Value("light"),
		Radio(Text("Dark")).Value("dark"),
		Radio(Text("System")).Value("system"),
	).Name("theme").DefaultValue("system").OrientationHorizontal().PaletteBlue()
}

func radioGroupWithDisabledOption() IsComponent {
	return RadioGroup(
		Radio(Text("Card")).Value("card"),
		Radio(Text("Bank transfer")).Value("bank"),
		Radio(Text("Cash on delivery (unavailable)")).Value("cash").Disabled(),
	).Name("payment").DefaultValue("card")
}

func radioGroupStates() IsComponent {
	return Wrap(
		ShippingSpeedRadioGroup("shipping-invalid").Invalid(),
		ShippingSpeedRadioGroup("shipping-read-only").ReadOnly(),
		ShippingSpeedRadioGroup("shipping-disabled").Disabled(),
	).Gap(10)
}

func radioGroupInField() IsComponent {
	return Field(
		FieldLabel(Text("Delivery")),
		RadioGroup(
			Radio(Text("Leave at the door")).Value("door"),
			Radio(Text("Hand it to me")).Value("hand"),
		).Name("delivery"),
		FieldHelperText(Text("We text you before we arrive.")),
		FieldErrorText(Text("Choose how to deliver.")),
	).Required().Invalid()
}
