package component

func init() {
	Register(ComponentPage{
		Name:        "NativeSelect",
		Summary:     "The browser's own drop-down list of choices, styled to match the other form controls.",
		AlsoKnownAs: []string{"Select", "Drop-down", "Combo box (native)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicNativeSelect),
			Demonstrate("Variants", nativeSelectVariants),
			Demonstrate("Sizes", nativeSelectSizes),
			Demonstrate("Option groups", nativeSelectOptionGroups),
			Demonstrate("States", nativeSelectStates),
			Demonstrate("In a field", nativeSelectInField),
		},
		Parts: []AnatomyPart{
			Anatomy("NativeSelect", "div", "Holds the select and its indicator."),
			Anatomy("field", "select", "The native select element."),
			Anatomy("NativeSelectOption", "option", "One choice."),
			Anatomy("NativeSelectOptionGroup", "optgroup", "A labelled set of choices."),
			Anatomy("indicator", "svg", "The chevron at the end; it ignores the pointer."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space, Enter, Alt+Arrow Down", "Opens the list of choices."),
			Keystroke("Arrow Up, Arrow Down", "Moves to the previous or next choice."),
			Keystroke("Letters", "Jump to the first choice starting with them."),
			Keystroke("Escape", "Closes the list without changing the choice."),
		},
		Accessibility: []string{
			"It is a native select: the picker, typeahead, the phone's own wheel and form submission are the browser's.",
			"A placeholder is a disabled, empty first choice, so a required select cannot be submitted until the user picks.",
			"Give it a name with a Field label.",
		},
	})
}

// FruitNativeSelect is the select the variant, size and state examples
// restyle: four fruits under a placeholder.
func FruitNativeSelect() *NativeSelectRootComponent {
	return NativeSelect(
		NativeSelectOption("apple", Text("Apple")),
		NativeSelectOption("banana", Text("Banana")),
		NativeSelectOption("mango", Text("Mango")),
		NativeSelectOption("durian", Text("Durian")),
	).Name("fruit").Placeholder("Choose a fruit")
}

func basicNativeSelect() IsComponent {
	return NativeSelect(
		NativeSelectOption("apple", Text("Apple")),
		NativeSelectOption("banana", Text("Banana")),
		NativeSelectOption("mango", Text("Mango")),
		NativeSelectOption("durian", Text("Durian")),
	).Name("fruit").Placeholder("Choose a fruit")
}

func nativeSelectVariants() IsComponent {
	return Stack(
		FruitNativeSelect().VariantOutline(),
		FruitNativeSelect().VariantSubtle(),
		FruitNativeSelect().VariantPlain(),
		FruitNativeSelect().VariantGhost(),
	).Gap(4)
}

func nativeSelectSizes() IsComponent {
	return Stack(
		FruitNativeSelect().SizeExtraSmall(),
		FruitNativeSelect().SizeSmall(),
		FruitNativeSelect().SizeMedium(),
		FruitNativeSelect().SizeLarge(),
		FruitNativeSelect().SizeExtraLarge(),
	).Gap(4)
}

func nativeSelectOptionGroups() IsComponent {
	return NativeSelect(
		NativeSelectOptionGroup("Europe",
			NativeSelectOption("amsterdam", Text("Amsterdam")),
			NativeSelectOption("lisbon", Text("Lisbon")),
		),
		NativeSelectOptionGroup("Asia",
			NativeSelectOption("jakarta", Text("Jakarta")),
			NativeSelectOption("tokyo", Text("Tokyo")),
			NativeSelectOption("kyoto", Text("Kyoto (fully booked)")).Disabled(),
		),
	).Name("city").DefaultValue("jakarta")
}

func nativeSelectStates() IsComponent {
	return Stack(
		FruitNativeSelect().Required(),
		FruitNativeSelect().Invalid(),
		FruitNativeSelect().DefaultValue("mango").Disabled(),
	).Gap(4)
}

func nativeSelectInField() IsComponent {
	return Field(
		FieldLabel(Text("Time zone")),
		NativeSelect(
			NativeSelectOption("utc", Text("UTC")),
			NativeSelectOption("asia-jakarta", Text("Asia/Jakarta (UTC+7)")),
			NativeSelectOption("europe-amsterdam", Text("Europe/Amsterdam (UTC+1)")),
		).Name("time-zone").DefaultValue("asia-jakarta").PaletteTeal(),
		FieldHelperText(Text("Used for reminders and reports.")),
	).Required()
}
