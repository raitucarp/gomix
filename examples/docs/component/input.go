package component

func init() {
	Register(ComponentPage{
		Name:        "Input",
		Summary:     "A single-line text box, with variants, sizes, and icons or text attached at either end.",
		AlsoKnownAs: []string{"Text field", "Text box", "Input group"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicInput),
			Demonstrate("Variants", inputVariants),
			Demonstrate("Sizes", inputSizes),
			Demonstrate("Types", inputTypes),
			Demonstrate("States", inputStates),
			Demonstrate("Start and end elements", inputElements),
			Demonstrate("Addons", inputAddons),
			Demonstrate("Focus colour", inputPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("Input", "input", "The native text input."),
			Anatomy("InputGroup", "div", "Joins an input with its elements and addons."),
			Anatomy("InputStartElement", "div", "An icon or text drawn inside the input, before the text."),
			Anatomy("InputEndElement", "div", "An icon, text or button drawn inside the input, after the text."),
			Anatomy("InputAddon", "div", "A box attached outside the input, such as a unit or a domain."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the input."),
			Keystroke("Enter", "Submits the form the input belongs to."),
		},
		Accessibility: []string{
			"It is a native input: typing, autofill, validation and form submission are the browser's.",
			"Give it a name with a Field label; a placeholder is not a label.",
			"Start and end elements ignore the pointer, so clicking an icon focuses the input; buttons and links inside them stay clickable.",
			"Invalid sets aria-invalid, so assistive technology announces the error.",
		},
	})
}

func basicInput() IsComponent {
	return Input().Name("search").Placeholder("Search the docs")
}

func inputVariants() IsComponent {
	return Div(
		Input().VariantOutline().Placeholder("Outline"),
		Input().VariantSubtle().Placeholder("Subtle"),
		Input().VariantFlushed().Placeholder("Flushed"),
	).Element().Style(CssGrid(), Gap(4))
}

func inputSizes() IsComponent {
	return Div(
		Input().SizeExtraSmall().Placeholder("Extra small"),
		Input().SizeSmall().Placeholder("Small"),
		Input().SizeMedium().Placeholder("Medium"),
		Input().SizeLarge().Placeholder("Large"),
		Input().SizeExtraLarge().Placeholder("Extra large"),
	).Element().Style(CssGrid(), Gap(4))
}

func inputTypes() IsComponent {
	return Div(
		Input().TypeEmail().Placeholder("Email"),
		Input().TypePassword().Placeholder("Password"),
		Input().TypeNumber().Placeholder("Number"),
		Input().TypeDate(),
		Input().TypeTime(),
	).Element().Style(CssGrid(), Gap(4))
}

func inputStates() IsComponent {
	return Div(
		Input().Placeholder("Required").Required(),
		Input().Value("Invalid value").Invalid(),
		Input().Value("Read-only").ReadOnly(),
		Input().Placeholder("Disabled").Disabled(),
	).Element().Style(CssGrid(), Gap(4))
}

func inputElements() IsComponent {
	return Div(
		InputGroup(
			InputStartElement(Text("#")),
			Input().Placeholder("Channel name"),
		),
		InputGroup(
			InputStartElement(Text("$")),
			Input().TypeNumber().Placeholder("0.00"),
			InputEndElement(Text("USD")),
		),
		InputGroup(
			Input().MaxLength(80).Placeholder("Title"),
			InputEndElement(Text("0/80")),
		),
	).Element().Style(CssGrid(), Gap(4))
}

func inputAddons() IsComponent {
	return Div(
		InputGroup(
			InputAddon(Text("https://")),
			Input().Placeholder("your-site"),
			InputAddon(Text(".com")),
		),
		InputGroup(
			Input().TypeNumber().Placeholder("Weight").VariantSubtle(),
			InputAddon(Text("kg")),
		),
		InputGroup(
			InputAddon(Text("@")),
			Input().Placeholder("username").SizeLarge(),
		),
	).Element().Style(CssGrid(), Gap(4))
}

func inputPalettes() IsComponent {
	return Div(
		Input().Placeholder("Blue focus ring").PaletteBlue(),
		Input().Placeholder("Green focus ring").PaletteGreen(),
		Input().Placeholder("Purple focus ring").PalettePurple(),
	).Element().Style(CssGrid(), Gap(4))
}
