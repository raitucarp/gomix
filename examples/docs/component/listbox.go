package component

func init() {
	Register(ComponentPage{
		Name:        "Listbox",
		Summary:     "A list of options shown inline, from which the user picks one or several.",
		AlsoKnownAs: []string{"Selection list", "Listbox (WAI-ARIA)", "Option list"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicListbox),
			Demonstrate("Groups and descriptions", groupedListbox),
			Demonstrate("Several at once", multipleListbox),
			Demonstrate("Horizontal", horizontalListbox),
			Demonstrate("Grid", gridListbox),
			Demonstrate("Variants", listboxVariants),
			Demonstrate("Sizes", listboxSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Listbox", "div", "Holds the label, the list and the hidden inputs that submit the selection."),
			Anatomy("ListboxItem", "div", "One option: its label, an optional icon and description, and a check shown when selected."),
			Anatomy("ListboxItemGroup", "div", "A labelled group of options."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Down, Arrow Up", "Moves the highlight to the next or previous option; Arrow Left and Arrow Right in a horizontal list or a grid."),
			Keystroke("Home, End", "Moves the highlight to the first or last option."),
			Keystroke("Enter, Space", "Selects the highlighted option, or toggles it in a multiple list."),
			Keystroke("Shift + Arrow", "Moves the highlight and toggles the option it lands on, in a multiple list."),
			Keystroke("Control + A", "Selects every option, or none when all are selected, in a multiple list."),
			Keystroke("Letters", "Moves the highlight to the next option starting with the typed text."),
		},
		Accessibility: []string{
			"The list has role listbox and keeps focus; aria-activedescendant names the highlighted option, so screen readers announce it as the arrows move.",
			"Options have role option and aria-selected; disabled options have aria-disabled and are skipped by the keyboard.",
			"The selection is rendered on the server and submitted through hidden inputs named after the listbox, so forms work before any script runs.",
		},
	})
}

func basicListbox() IsComponent {
	return Listbox("language",
		ListboxItem("go", "Go"),
		ListboxItem("rust", "Rust"),
		ListboxItem("zig", "Zig"),
		ListboxItem("cobol", "COBOL").Disabled(),
	).Label("Favourite language").DefaultValue("go")
}

func groupedListbox() IsComponent {
	return Listbox("plan",
		ListboxItemGroup("Monthly",
			ListboxItem("starter", "Starter").Description("1 project, community support"),
			ListboxItem("team", "Team").Description("10 projects, email support"),
		),
		ListboxItemGroup("Yearly",
			ListboxItem("business", "Business").Description("Unlimited projects, two months free"),
		),
	).Label("Plan").DefaultValue("team")
}

func multipleListbox() IsComponent {
	return Listbox("toppings",
		ListboxItem("cheese", "Extra cheese"),
		ListboxItem("mushrooms", "Mushrooms"),
		ListboxItem("olives", "Olives"),
		ListboxItem("peppers", "Peppers"),
	).Label("Toppings").Multiple().DefaultValue("cheese", "olives")
}

func horizontalListbox() IsComponent {
	return Listbox("alignment",
		ListboxItem("left", "Left"),
		ListboxItem("center", "Center"),
		ListboxItem("right", "Right"),
	).Label("Alignment").Horizontal().DefaultValue("center").VariantSolid()
}

func gridListbox() IsComponent {
	return Listbox("seat",
		ListboxItem("1a", "1A"), ListboxItem("1b", "1B"), ListboxItem("1c", "1C"),
		ListboxItem("2a", "2A"), ListboxItem("2b", "2B").Disabled(), ListboxItem("2c", "2C"),
		ListboxItem("3a", "3A"), ListboxItem("3b", "3B"), ListboxItem("3c", "3C"),
	).Label("Seat").Columns(3).DefaultValue("1c")
}

func listboxVariants() IsComponent {
	return Div(
		fruitListbox("subtle").VariantSubtle(),
		fruitListbox("solid").VariantSolid(),
		fruitListbox("plain").VariantPlain(),
	).Element().Style(CssGrid(), GridCols(3), Gap(6))
}

func listboxSizes() IsComponent {
	return Div(
		fruitListbox("small").SizeSmall(),
		fruitListbox("medium").SizeMedium(),
		fruitListbox("large").SizeLarge(),
	).Element().Style(CssGrid(), GridCols(3), Gap(6))
}

// fruitListbox is the listbox the examples above restyle; name keeps each one's
// ids apart.
func fruitListbox(name string) *ListboxRootComponent {
	return Listbox("fruit-"+name,
		ListboxItem("apple", "Apple"),
		ListboxItem("banana", "Banana"),
		ListboxItem("cherry", "Cherry"),
	).Label(name).DefaultValue("banana")
}
