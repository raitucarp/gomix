package component

import "github.com/raitucarp/gomix/element"

func init() {
	Register(ComponentPage{
		Name:        "Menu",
		Summary:     "A list of actions or options that opens from a button, with keyboard navigation, checkable items and submenus.",
		AlsoKnownAs: []string{"Dropdown menu", "Menu button", "Menu (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicMenu),
			Demonstrate("Groups and commands", groupedMenu),
			Demonstrate("Checkbox items", checkboxMenu),
			Demonstrate("Radio items", radioMenu),
			Demonstrate("Submenu", submenuMenu),
			Demonstrate("Links and disabled items", linkMenu),
			Demonstrate("Variants and sizes", menuVariants),
		},
		Parts: []AnatomyPart{
			Anatomy("Menu", "div", "Holds the trigger and the list, and the menu's options."),
			Anatomy("MenuTrigger", "button", "Opens the menu."),
			Anatomy("MenuContent", "div[popover][role=menu]", "A list of items, anchored to its trigger."),
			Anatomy("MenuItem", "button", "An action; a link with Href."),
			Anatomy("MenuItemCommand", "kbd", "The keyboard shortcut shown at the end of an item."),
			Anatomy("MenuCheckboxItem", "button[role=menuitemcheckbox]", "An option turned on or off."),
			Anatomy("MenuRadioItemGroup", "div[role=group]", "A set of radio items of which one is chosen."),
			Anatomy("MenuRadioItem", "button[role=menuitemradio]", "One option of a radio item group."),
			Anatomy("MenuItemGroup", "div[role=group]", "Related items under a label."),
			Anatomy("MenuItemGroupLabel", "div", "Names an item group."),
			Anatomy("MenuSeparator", "hr", "A line between groups of items."),
			Anatomy("MenuSubmenu", "div", "A trigger item and the list it opens beside it."),
			Anatomy("MenuTriggerItem", "button", "The item that opens a submenu."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space, Arrow Down", "On the trigger, opens the menu and focuses its first item."),
			Keystroke("Arrow Up", "On the trigger, opens the menu and focuses its last item."),
			Keystroke("Arrow Down, Arrow Up", "Moves focus to the next or previous item."),
			Keystroke("Home, End", "Moves focus to the first or last item."),
			Keystroke("A letter", "Moves focus to the next item starting with it."),
			Keystroke("Enter, Space", "Chooses the focused item; checkbox and radio items keep the menu open."),
			Keystroke("Arrow Right", "On a trigger item, opens its submenu."),
			Keystroke("Arrow Left", "In a submenu, closes it and returns to its trigger item."),
			Keystroke("Escape", "Closes the list and returns focus to its trigger."),
			Keystroke("Tab", "Closes the menu and moves focus on."),
		},
		Accessibility: []string{
			"Each list is a native popover with the menu role, so Escape and clicks outside close it and focus returns to the trigger.",
			"The trigger has aria-haspopup=\"menu\" and an aria-expanded state kept current as the menu opens and closes.",
			"Items take focus one at a time: the menu is a single tab stop, and the arrow keys move within it.",
			"Checkbox and radio items announce their state through aria-checked.",
		},
	})
}

func basicMenu() IsComponent {
	return Menu("actions-menu",
		MenuTrigger(Text("Actions")),
		MenuContent(
			MenuItem("rename", Text("Rename")),
			MenuItem("duplicate", Text("Duplicate")),
			MenuItem("archive", Text("Archive")),
			MenuSeparator(),
			MenuItem("delete", Text("Delete")).Danger(),
		),
	)
}

func groupedMenu() IsComponent {
	return Menu("edit-menu",
		MenuTrigger(Text("Edit")),
		MenuContent(
			MenuItemGroup(
				MenuItemGroupLabel(Text("History")),
				MenuItem("undo", Text("Undo"), MenuItemCommand("Ctrl Z")),
				MenuItem("redo", Text("Redo"), MenuItemCommand("Ctrl Y")),
			),
			MenuSeparator(),
			MenuItemGroup(
				MenuItemGroupLabel(Text("Clipboard")),
				MenuItem("cut", Text("Cut"), MenuItemCommand("Ctrl X")),
				MenuItem("copy", Text("Copy"), MenuItemCommand("Ctrl C")),
				MenuItem("paste", Text("Paste"), MenuItemCommand("Ctrl V")),
			),
		),
	)
}

func checkboxMenu() IsComponent {
	return Menu("view-menu",
		MenuTrigger(Text("View")),
		MenuContent(
			MenuCheckboxItem("toolbar", Text("Toolbar")).Checked(),
			MenuCheckboxItem("status-bar", Text("Status bar")).Checked(),
			MenuCheckboxItem("minimap", Text("Minimap")),
		),
	)
}

func radioMenu() IsComponent {
	return Menu("sort-menu",
		MenuTrigger(Text("Sort by")),
		MenuContent(
			MenuRadioItemGroup(
				MenuRadioItem("name", Text("Name")),
				MenuRadioItem("date", Text("Date modified")),
				MenuRadioItem("size", Text("Size")),
			).Value("date").Label("Sort by"),
		),
	)
}

func submenuMenu() IsComponent {
	return Menu("file-menu",
		MenuTrigger(Text("File")),
		MenuContent(
			MenuItem("new", Text("New file"), MenuItemCommand("Ctrl N")),
			MenuItem("open", Text("Open"), MenuItemCommand("Ctrl O")),
			MenuSubmenu("file-menu-share",
				MenuTriggerItem(Text("Share")),
				MenuContent(
					MenuItem("email", Text("Email link")),
					MenuItem("message", Text("Message")),
					MenuSubmenu("file-menu-more",
						MenuTriggerItem(Text("More")),
						MenuContent(MenuItem("embed", Text("Embed code")), MenuItem("print", Text("Print"))),
					),
				),
			),
			MenuSeparator(),
			MenuItem("close", Text("Close window")),
		),
	)
}

func linkMenu() IsComponent {
	return Menu("help-menu",
		MenuTrigger(Text("Help")),
		MenuContent(
			MenuItem("guide", Text("User guide")).Href("#guide"),
			MenuItem("shortcuts", Text("Keyboard shortcuts")).Href("#shortcuts"),
			MenuItem("chat", Text("Chat with support (offline)")).Disabled(),
		),
	)
}

func menuVariants() IsComponent {
	return Wrap(
		OptionsMenu("subtle-menu", "Subtle").VariantSubtle(),
		OptionsMenu("solid-menu", "Solid").VariantSolid().PaletteBlue(),
		OptionsMenu("small-menu", "Small").SizeSmall(),
	).Gap(3)
}

// OptionsMenu is the menu the variant example restyles: a trigger
// labelled label opening three options.
func OptionsMenu(identifier string, label string) *MenuRootComponent {
	return Menu(element.ElementIdentifier(identifier),
		MenuTrigger(Text(label)),
		MenuContent(
			MenuItem("first", Text("First option")),
			MenuItem("second", Text("Second option")),
			MenuItem("third", Text("Third option")),
		),
	)
}
