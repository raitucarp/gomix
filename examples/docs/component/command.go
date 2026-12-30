package component

func init() {
	Register(ComponentPage{
		Name:        "Command",
		Summary:     "A search box over a list of commands, for running actions and jumping to pages from the keyboard.",
		AlsoKnownAs: []string{"Command palette", "Command menu", "Spotlight", "cmdk"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCommand),
			Demonstrate("In a dialog", commandInDialog),
			Demonstrate("Variants", commandVariants),
			Demonstrate("Sizes", commandSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Command", "div", "Holds the search input, the list of commands and the empty message."),
			Anatomy("CommandItem", "div", "One command: its label, an optional icon and the keys that run it elsewhere."),
			Anatomy("CommandItemGroup", "div", "A labelled group of commands, hidden when typing filters out all of them."),
			Anatomy("CommandSeparator", "div", "A line between groups, hidden while the user types."),
			Anatomy("CommandModal", "dialog", "A modal dialog holding the palette, opened by a trigger or a keyboard shortcut."),
			Anatomy("CommandModalTrigger", "button", "Opens the dialog, through the platform's invoker commands."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Typing", "Filters the commands by every typed word, matching labels and keywords."),
			Keystroke("Arrow Down, Arrow Up", "Moves the highlight, wrapping from the last command to the first."),
			Keystroke("Control + Home, Control + End", "Moves the highlight to the first or last command."),
			Keystroke("Enter", "Runs the highlighted command."),
			Keystroke("Escape", "Empties the input; when it is empty, closes the dialog."),
			Keystroke("Control + K, Command + K", "Opens or closes the dialog, when the modal has that hotkey."),
		},
		Accessibility: []string{
			"The input has role combobox with an always expanded listbox; aria-activedescendant names the highlighted command, which also carries aria-selected.",
			"Commands showing keys carry aria-keyshortcuts; the shortcuts are only shown, the app binds them.",
			"The modal is a dialog element opened with showModal, so focus is trapped inside it, the input is focused when it opens and focus returns to the trigger when it closes.",
			"Running a command dispatches a gomix-command event with its value from the palette, follows its link when it has one, and closes the dialog.",
		},
	})
}

func basicCommand() IsComponent {
	return Command("actions",
		CommandItemGroup("Pages",
			CommandItem("home", "Home").Href("/"),
			CommandItem("components", "Components").Href("/components/").Keywords("catalogue"),
		),
		CommandSeparator(),
		CommandItemGroup("Account",
			CommandItem("profile", "Profile").Shortcut("Ctrl", "P"),
			CommandItem("settings", "Settings").Shortcut("Ctrl", ","),
			CommandItem("billing", "Billing").Disabled(),
		),
	).Placeholder("Type a command or search").Empty("No command found")
}

func commandInDialog() IsComponent {
	palette := Command("everywhere",
		CommandItemGroup("Suggestions",
			CommandItem("new-file", "New file").Shortcut("Ctrl", "N"),
			CommandItem("open-file", "Open file").Shortcut("Ctrl", "O"),
		),
		CommandItemGroup("Theme",
			CommandItem("dark", "Use dark theme").Keywords("night"),
			CommandItem("light", "Use light theme").Keywords("day"),
		),
	).Placeholder("What do you need?")
	modal := CommandModal(palette).Hotkey("k")
	return Box(CommandModalTrigger(modal, Text("Search… (Ctrl K)")), modal)
}

func commandVariants() IsComponent {
	return SimpleGrid(
		ClipboardCommandPalette("outline").VariantOutline(),
		ClipboardCommandPalette("elevated").VariantElevated(),
		ClipboardCommandPalette("plain").VariantPlain(),
	).Columns(3).Gap(6)
}

func commandSizes() IsComponent {
	return SimpleGrid(
		ClipboardCommandPalette("small").SizeSmall(),
		ClipboardCommandPalette("medium").SizeMedium(),
		ClipboardCommandPalette("large").SizeLarge(),
	).Columns(3).Gap(6)
}

// ClipboardCommandPalette is the palette the examples above restyle; name
// keeps each one's ids apart.
func ClipboardCommandPalette(name string) *CommandRootComponent {
	return Command("palette-"+name,
		CommandItem("copy", "Copy").Shortcut("Ctrl", "C"),
		CommandItem("paste", "Paste").Shortcut("Ctrl", "V"),
	).Placeholder(name)
}
