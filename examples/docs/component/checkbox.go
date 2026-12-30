package component

func init() {
	Register(ComponentPage{
		Name:        "Checkbox",
		Summary:     "Turns an option on or off, alone or as one of a group of options.",
		AlsoKnownAs: []string{"Check box", "Tick box", "Checkbox group"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCheckbox),
			Demonstrate("Variants", checkboxVariants),
			Demonstrate("Sizes", checkboxSizes),
			Demonstrate("Indeterminate", indeterminateCheckbox),
			Demonstrate("States", checkboxStates),
			Demonstrate("Colours", checkboxPalettes),
			Demonstrate("Group", checkboxGroup),
			Demonstrate("Horizontal group", horizontalCheckboxGroup),
		},
		Parts: []AnatomyPart{
			Anatomy("Checkbox", "label", "Holds the box and its label; clicking anywhere on it toggles the checkbox."),
			Anatomy("control", "span", "The box, over a native checkbox input that keeps focus, state and form value."),
			Anatomy("indicator", "svg", "The tick, shown while checked."),
			Anatomy("indeterminate-indicator", "svg", "The dash, shown while indeterminate."),
			Anatomy("label", "span", "The text after the box."),
			Anatomy("CheckboxGroup", "div", "Groups checkboxes under one name; role group."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Toggles the focused checkbox."),
			Keystroke("Tab", "Moves focus to the next checkbox."),
		},
		Accessibility: []string{
			"Each checkbox is a native input inside its label: it is announced with its name and state, and submits its value with the form without script.",
			"Indeterminate sets the input's indeterminate state, so it is announced as mixed; checking it clears the state.",
			"Read-only keeps the state but still submits it: a small shared script cancels clicks and sets aria-readonly.",
			"Name a group with the legend of a Fieldset or the label of a Field around it.",
		},
	})
}

func basicCheckbox() IsComponent {
	return Checkbox(Text("Email me when someone replies")).Name("replies")
}

func checkboxVariants() IsComponent {
	return Div(
		Checkbox(Text("Solid")).VariantSolid().Checked(),
		Checkbox(Text("Outline")).VariantOutline().Checked(),
		Checkbox(Text("Subtle")).VariantSubtle().Checked(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(6))
}

func checkboxSizes() IsComponent {
	return Div(
		Checkbox(Text("Extra small")).SizeExtraSmall().Checked(),
		Checkbox(Text("Small")).SizeSmall().Checked(),
		Checkbox(Text("Medium")).SizeMedium().Checked(),
		Checkbox(Text("Large")).SizeLarge().Checked(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(6))
}

func indeterminateCheckbox() IsComponent {
	return Div(
		Checkbox(Text("All fruit")).Indeterminate(),
		Div(
			Checkbox(Text("Apples")).Name("fruit").Value("apples").Checked(),
			Checkbox(Text("Pears")).Name("fruit").Value("pears"),
		).Element().Style(CssGrid(), Gap(2), Ps(6)),
	).Element().Style(CssGrid(), Gap(2))
}

func checkboxStates() IsComponent {
	return Div(
		Checkbox(Text("Required")).Required(),
		Checkbox(Text("Invalid")).Invalid(),
		Checkbox(Text("Read-only")).ReadOnly().Checked(),
		Checkbox(Text("Disabled")).Disabled(),
		Checkbox(Text("Disabled and checked")).Disabled().Checked(),
	).Element().Style(CssGrid(), Gap(3))
}

func checkboxPalettes() IsComponent {
	return Div(
		Checkbox(Text("Blue")).PaletteBlue().Checked(),
		Checkbox(Text("Green")).PaletteGreen().Checked(),
		Checkbox(Text("Orange")).PaletteOrange().Checked(),
		Checkbox(Text("Pink")).PalettePink().Checked(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(6))
}

func pizzaToppings() *CheckboxGroupComponent {
	return CheckboxGroup(
		Checkbox(Text("Mozzarella")).Value("mozzarella"),
		Checkbox(Text("Mushrooms")).Value("mushrooms"),
		Checkbox(Text("Olives")).Value("olives"),
		Checkbox(Text("Basil")).Value("basil"),
	).Name("toppings").DefaultValue("mozzarella", "basil")
}

func checkboxGroup() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Toppings")),
		FieldsetHelperText(Text("Pick as many as you like.")),
		FieldsetContent(pizzaToppings()),
	)
}

func horizontalCheckboxGroup() IsComponent {
	return pizzaToppings().OrientationHorizontal().VariantOutline().PaletteGreen()
}
