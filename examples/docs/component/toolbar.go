package component

func init() {
	Register(ComponentPage{
		Name:        "Toolbar",
		Summary:     "A row of controls that is a single Tab stop, with the arrow keys moving between them.",
		AlsoKnownAs: []string{"Toolbar (Open UI)", "Action bar"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicToolbar),
			Demonstrate("Groups and separators", toolbarGroups),
			Demonstrate("Variants", toolbarVariants),
			Demonstrate("Sizes", toolbarSizes),
			Demonstrate("Vertical", verticalToolbar),
			Demonstrate("Links and disabled controls", toolbarLinks),
		},
		Parts: []AnatomyPart{
			Anatomy("Toolbar", "div", "Holds the controls; role=\"toolbar\" and the focus group."),
			Anatomy("ToolbarButton", "button", "A button; Pressed shows it switched on."),
			Anatomy("ToolbarLink", "a", "A link styled like the buttons."),
			Anatomy("ToolbarItem", "any", "Another control, joining the focus order without restyling."),
			Anatomy("ToolbarGroup", "div", "Related controls; role=\"group\"."),
			Anatomy("ToolbarSeparator", "div", "A line between groups; role=\"separator\"."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus into the toolbar, to the control focused last, and out again."),
			Keystroke("Arrow Right, Arrow Left", "Moves focus to the next or previous control, stopping at the ends."),
			Keystroke("Arrow Down, Arrow Up", "Moves focus in a vertical toolbar."),
			Keystroke("Home, End", "Moves focus to the first or last control."),
			Keystroke("Enter, Space", "Activates the focused control."),
		},
		Accessibility: []string{
			"The toolbar has role=\"toolbar\"; name it with Label. A vertical toolbar adds aria-orientation=\"vertical\".",
			"Only one control is in the Tab order at a time; disabled controls are skipped.",
			"Give buttons that show only an icon or a letter a Label, as in \"Bold\".",
		},
	})
}

func basicToolbar() IsComponent {
	return Toolbar(
		ToolbarButton(Text("B")).Label("Bold").Pressed(),
		ToolbarButton(Text("I")).Label("Italic"),
		ToolbarButton(Text("U")).Label("Underline"),
	).Label("Text style")
}

func toolbarGroups() IsComponent {
	return Toolbar(
		ToolbarGroup(ToolbarButton(Text("Undo")), ToolbarButton(Text("Redo"))).Label("History"),
		ToolbarSeparator(),
		ToolbarGroup(ToolbarButton(Text("Left")), ToolbarButton(Text("Centre")), ToolbarButton(Text("Right"))).Label("Alignment"),
	).Label("Editor")
}

func toolbarVariants() IsComponent {
	return Stack(
		Toolbar(ToolbarButton(Text("Cut")), ToolbarButton(Text("Copy")), ToolbarButton(Text("Paste"))).VariantOutline().Label("Outline"),
		Toolbar(ToolbarButton(Text("Cut")), ToolbarButton(Text("Copy")), ToolbarButton(Text("Paste"))).VariantSubtle().Label("Subtle"),
		Toolbar(ToolbarButton(Text("Cut")), ToolbarButton(Text("Copy")), ToolbarButton(Text("Paste"))).VariantPlain().Label("Plain"),
	).Gap(4).AlignStart()
}

func toolbarSizes() IsComponent {
	return Stack(
		Toolbar(ToolbarButton(Text("Zoom in")), ToolbarButton(Text("Zoom out"))).SizeSmall().Label("Small"),
		Toolbar(ToolbarButton(Text("Zoom in")), ToolbarButton(Text("Zoom out"))).SizeMedium().Label("Medium"),
		Toolbar(ToolbarButton(Text("Zoom in")), ToolbarButton(Text("Zoom out"))).SizeLarge().Label("Large"),
	).Gap(4).AlignStart()
}

func verticalToolbar() IsComponent {
	return Toolbar(
		ToolbarButton(Text("Select")).Pressed(),
		ToolbarButton(Text("Draw")),
		ToolbarSeparator(),
		ToolbarButton(Text("Erase")),
	).OrientationVertical().Label("Drawing tools")
}

func toolbarLinks() IsComponent {
	return Toolbar(
		ToolbarButton(Text("Share")),
		ToolbarButton(Text("Delete")).Disabled(),
		ToolbarSeparator(),
		ToolbarLink("#", Text("Help")),
	).PaletteBlue().Label("Document")
}
