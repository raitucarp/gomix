package component

func init() {
	Register(ComponentPage{
		Name:        "NumberInput",
		Summary:     "A field for a number, with buttons and keys to step it up and down, limits and locale-aware formatting.",
		AlsoKnownAs: []string{"Spin button", "Stepper", "Numeric input"},
		Examples: []Demonstration{
			Demonstrate("Limits and steps", limitedNumberInput),
			Demonstrate("Basic", basicNumberInput),
			Demonstrate("Currency", currencyNumberInput),
			Demonstrate("Percent and units", formattedNumberInputs),
			Demonstrate("Stepper layout", stepperNumberInput),
			Demonstrate("Variants", numberInputVariants),
			Demonstrate("Sizes", numberInputSizes),
			Demonstrate("States", numberInputStates),
		},
		Parts: []AnatomyPart{
			Anatomy("NumberInput", "div", "Holds the field and the step buttons."),
			Anatomy("Input", "input", "A native number field without JavaScript; a text spin button that shows the formatted number with it."),
			Anatomy("Control", "div", "Groups the step buttons beside the field."),
			Anatomy("Increment trigger", "button", "Steps the number up; held down, it repeats."),
			Anatomy("Decrement trigger", "button", "Steps the number down; held down, it repeats."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Up, Arrow Down", "Steps the number up or down."),
			Keystroke("Shift + Arrow Up, Shift + Arrow Down", "Steps ten times as far."),
			Keystroke("Page Up, Page Down", "Steps by the large step, ten steps unless LargeStep says otherwise."),
			Keystroke("Home, End", "Goes to the minimum or the maximum."),
			Keystroke("Enter", "Applies and formats what was typed."),
		},
		Accessibility: []string{
			"The field is a spin button with aria-valuenow, aria-valuemin and aria-valuemax, and aria-valuetext for the formatted number.",
			"The step buttons are left out of the Tab order, as the arrow keys do the same; they are labelled \"Increase\" and \"Decrease\".",
			"The submitted value is the plain number, whatever the format shows: a hidden input carries it.",
			"Without JavaScript the field is a native number input with the same name, limits and step.",
		},
	})
}

func basicNumberInput() IsComponent {
	return Field(
		FieldLabel(Text("Guests")),
		NumberInput().Name("guests").DefaultValue(2),
	).Id("guests").Component().MaxWXs()
}

func limitedNumberInput() IsComponent {
	return NumberInput().Name("volume").DefaultValue(50).Minimum(0).Maximum(100).Step(5).LargeStep(25)
}

func currencyNumberInput() IsComponent {
	return Stack(
		NumberInput().Name("price").DefaultValue(1299.5).Currency("USD").Step(0.5),
		NumberInput().Name("preis").DefaultValue(1299.5).Currency("EUR").Locale("de-DE").Step(0.5),
	).Gap(4).Component().MaxWXs()
}

func formattedNumberInputs() IsComponent {
	return Stack(
		NumberInput().Name("discount").DefaultValue(0.15).Percent().Step(0.05).Minimum(0).Maximum(1),
		NumberInput().Name("distance").DefaultValue(12.5).Unit("kilometer").FractionDigits(1, 1).Step(0.5),
	).Gap(4).Component().MaxWXs()
}

func stepperNumberInput() IsComponent {
	return NumberInput().Name("quantity").DefaultValue(1).Minimum(1).Maximum(10).LayoutStepper()
}

func numberInputVariants() IsComponent {
	return Stack(
		NumberInput().Placeholder("Outline").VariantOutline(),
		NumberInput().Placeholder("Subtle").VariantSubtle(),
		NumberInput().Placeholder("Flushed").VariantFlushed(),
	).Gap(4).Component().MaxWXs()
}

func numberInputSizes() IsComponent {
	return Stack(
		NumberInput().DefaultValue(1).SizeExtraSmall(),
		NumberInput().DefaultValue(2).SizeSmall(),
		NumberInput().DefaultValue(3).SizeMedium(),
		NumberInput().DefaultValue(4).SizeLarge(),
	).Gap(4).Component().MaxWXs()
}

func numberInputStates() IsComponent {
	return Stack(
		NumberInput().DefaultValue(120).Maximum(100).Invalid(),
		NumberInput().DefaultValue(5).Disabled(),
		NumberInput().DefaultValue(5).ReadOnly(),
	).Gap(4).Component().MaxWXs()
}
