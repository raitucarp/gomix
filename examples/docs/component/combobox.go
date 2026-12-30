package component

func init() {
	Register(ComponentPage{
		Name:        "Combobox",
		Summary:     "A text input with a list of suggestions that narrows as the user types.",
		AlsoKnownAs: []string{"Autocomplete", "Typeahead", "Filterable select (Open UI)", "Combobox with list autocomplete (WAI-ARIA)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCombobox),
			Demonstrate("Groups and keywords", groupedCombobox),
			Demonstrate("Creating new values", creatableCombobox),
			Demonstrate("Matching from the start", startsWithCombobox),
			Demonstrate("Options from the server", remoteCombobox),
			Demonstrate("Variants", comboboxVariants),
			Demonstrate("Sizes", comboboxSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Combobox", "div", "Holds the label, the input with its buttons, the popover list and the hidden input."),
			Anatomy("ComboboxItem", "div", "One suggestion: its label, an optional icon and description, and a check when chosen."),
			Anatomy("ComboboxItemGroup", "div", "A labelled group of suggestions, hidden when typing filters out all of them."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Typing", "Filters the suggestions and opens the list."),
			Keystroke("Arrow Down, Arrow Up", "Opens the list, or moves the highlight through the visible suggestions."),
			Keystroke("Alt + Arrow Down", "Opens the list without moving the highlight."),
			Keystroke("Enter", "Chooses the highlighted suggestion and closes the list."),
			Keystroke("Escape", "Closes the list; when it is closed, clears the input."),
			Keystroke("Tab", "Closes the list and moves focus on."),
		},
		Accessibility: []string{
			"The input has role combobox with aria-autocomplete list, aria-expanded and aria-controls; focus stays in it while aria-activedescendant names the highlighted suggestion.",
			"The message shown when nothing matches has role status, so screen readers announce it.",
			"Leaving the input with text that matches no suggestion restores the chosen one's label; the chosen value is submitted through a hidden input named after the combobox.",
			"Remote only sets htmx attributes on the input: the server answers with ComboboxItem elements, which replace the listed ones.",
		},
	})
}

func basicCombobox() IsComponent {
	return Combobox("country",
		ComboboxItem("fr", "France"),
		ComboboxItem("de", "Germany"),
		ComboboxItem("id", "Indonesia"),
		ComboboxItem("jp", "Japan"),
		ComboboxItem("nl", "Netherlands"),
		ComboboxItem("es", "Spain"),
	).Label("Country").Placeholder("Search countries").Empty("No country matches")
}

func groupedCombobox() IsComponent {
	return Combobox("city",
		ComboboxItemGroup("Europe",
			ComboboxItem("ams", "Amsterdam").Keywords("Holland", "Netherlands"),
			ComboboxItem("ber", "Berlin").Keywords("Germany"),
		),
		ComboboxItemGroup("Asia",
			ComboboxItem("jkt", "Jakarta").Keywords("Indonesia").Description("Soekarno-Hatta"),
			ComboboxItem("hnd", "Tokyo").Keywords("Japan").Description("Haneda"),
		),
	).Label("Destination").Placeholder("City or country").OpenOnClick().DefaultValue("jkt")
}

func creatableCombobox() IsComponent {
	return Combobox("tag",
		ComboboxItem("bug", "bug"),
		ComboboxItem("documentation", "documentation"),
		ComboboxItem("enhancement", "enhancement"),
	).Label("Label").Placeholder("Find or create a label").Creatable("Create label")
}

func startsWithCombobox() IsComponent {
	return Combobox("element",
		ComboboxItem("h", "Hydrogen"),
		ComboboxItem("he", "Helium"),
		ComboboxItem("li", "Lithium"),
		ComboboxItem("be", "Beryllium"),
		ComboboxItem("b", "Boron"),
	).Label("Element").Placeholder("Type the first letters").FilterStartsWith()
}

func remoteCombobox() IsComponent {
	return Combobox("user",
		ComboboxItem("ada", "Ada Lovelace"),
		ComboboxItem("grace", "Grace Hopper"),
	).Label("Assignee").Placeholder("Search people").Remote(ComboboxRemoteOptions{
		Address:   "/people/search",
		Parameter: "name",
	})
}

func comboboxVariants() IsComponent {
	return Div(
		fruitCombobox("outline").VariantOutline(),
		fruitCombobox("subtle").VariantSubtle(),
		fruitCombobox("flushed").VariantFlushed(),
	).Element().Style(CssGrid(), GridCols(3), Gap(6))
}

func comboboxSizes() IsComponent {
	return Div(
		fruitCombobox("extra-small").SizeExtraSmall(),
		fruitCombobox("small").SizeSmall(),
		fruitCombobox("medium").SizeMedium(),
		fruitCombobox("large").SizeLarge(),
	).Element().Style(CssGrid(), GridCols(4), Gap(6))
}

// fruitCombobox is the combobox the examples above restyle; name keeps
// each one's ids apart.
func fruitCombobox(name string) *ComboboxRootComponent {
	return Combobox("fruit-"+name,
		ComboboxItem("apple", "Apple"),
		ComboboxItem("banana", "Banana"),
		ComboboxItem("cherry", "Cherry"),
	).Label(name).Placeholder("Fruit")
}
