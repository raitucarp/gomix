package component

func init() {
	Register(ComponentPage{
		Name:        "Select",
		Summary:     "A button that opens a list of options and shows the one chosen.",
		AlsoKnownAs: []string{"Dropdown", "Picker", "Customizable select (Open UI)", "Select-only combobox (WAI-ARIA)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSelect),
			Demonstrate("Groups and clearing", groupedSelect),
			Demonstrate("Several at once", multipleSelect),
			Demonstrate("Rich options", richSelect),
			Demonstrate("States", selectStates),
			Demonstrate("Variants", selectVariants),
			Demonstrate("Sizes", selectSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Select", "div", "Holds the label, the native select and the scripted picker."),
			Anatomy("SelectItem", "option, div", "One option, rendered both in the native select and in the scripted picker."),
			Anatomy("SelectItemGroup", "optgroup, div", "A labelled group of options."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space, Arrow Down, Arrow Up", "Opens the list, highlighting the chosen option."),
			Keystroke("Arrow Down, Arrow Up", "Moves the highlight while the list is open."),
			Keystroke("Home, End", "Moves the highlight to the first or last option."),
			Keystroke("Enter, Space", "Chooses the highlighted option and closes the list."),
			Keystroke("Escape, Alt + Arrow Up, Tab", "Closes the list."),
			Keystroke("Letters", "Chooses, or highlights when open, the next option starting with the typed text."),
		},
		Accessibility: []string{
			"A native select holds the value, so forms, validation and autofill work as usual; where the browser supports customizable selects (appearance: base-select) it is the control people use, styled by the recipe.",
			"Elsewhere, and for multiple selection or options with descriptions and icons, a scripted picker takes over: a button with role combobox and a popover listbox, following the WAI-ARIA select-only combobox pattern.",
			"The picker's button names the open list with aria-controls and the highlighted option with aria-activedescendant, and reports aria-expanded.",
		},
	})
}

func basicSelect() IsComponent {
	return Select("framework",
		SelectItem("gomix", "gomix"),
		SelectItem("htmx", "htmx"),
		SelectItem("alpine", "Alpine.js"),
		SelectItem("jquery", "jQuery").Disabled(),
	).Label("Framework").Placeholder("Choose a framework")
}

func groupedSelect() IsComponent {
	return Select("timezone",
		SelectItemGroup("Europe",
			SelectItem("europe-london", "London"),
			SelectItem("europe-berlin", "Berlin"),
		),
		SelectItemGroup("Asia",
			SelectItem("asia-jakarta", "Jakarta"),
			SelectItem("asia-tokyo", "Tokyo"),
		),
	).Label("Time zone").DefaultValue("asia-jakarta").Clearable()
}

func multipleSelect() IsComponent {
	return Select("days",
		SelectItem("monday", "Monday"),
		SelectItem("tuesday", "Tuesday"),
		SelectItem("wednesday", "Wednesday"),
		SelectItem("thursday", "Thursday"),
		SelectItem("friday", "Friday"),
	).Label("Office days").Multiple().DefaultValue("tuesday", "thursday").Clearable()
}

func richSelect() IsComponent {
	return Select("shipping",
		SelectItem("standard", "Standard").Description("3 to 5 working days, free"),
		SelectItem("express", "Express").Description("Next working day, 9 euros"),
		SelectItem("pickup", "Pick up in store").Description("Ready in two hours"),
	).Label("Delivery").DefaultValue("standard")
}

func selectStates() IsComponent {
	return Div(
		shirtSizeSelect("required").Required(),
		shirtSizeSelect("invalid").Invalid(),
		shirtSizeSelect("disabled").Disabled(),
	).Element().Style(CssGrid(), GridCols(3), Gap(6))
}

func selectVariants() IsComponent {
	return Div(
		shirtSizeSelect("outline").VariantOutline(),
		shirtSizeSelect("subtle").VariantSubtle(),
		shirtSizeSelect("ghost").VariantGhost(),
	).Element().Style(CssGrid(), GridCols(3), Gap(6))
}

func selectSizes() IsComponent {
	return Div(
		shirtSizeSelect("extra-small").SizeExtraSmall(),
		shirtSizeSelect("small").SizeSmall(),
		shirtSizeSelect("medium").SizeMedium(),
		shirtSizeSelect("large").SizeLarge(),
	).Element().Style(CssGrid(), GridCols(4), Gap(6))
}

// shirtSizeSelect is the select the examples above restyle; name keeps each one's
// ids apart.
func shirtSizeSelect(name string) *SelectRootComponent {
	return Select("size-"+name,
		SelectItem("s", "Small"),
		SelectItem("m", "Medium"),
		SelectItem("l", "Large"),
	).Label(name).Placeholder("T-shirt size")
}
