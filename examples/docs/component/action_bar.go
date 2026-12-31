package component

func init() {
	Register(ComponentPage{
		Name:        "ActionBar",
		Summary:     "A bar of actions that rises from the bottom of the page while items are selected.",
		AlsoKnownAs: []string{"Bulk actions bar", "Selection toolbar"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicActionBar),
			Demonstrate("Placements", actionBarPlacements),
		},
		Playground: Play(playedActionBar, actionBarFrame),
		Parts: []AnatomyPart{
			Anatomy("ActionBar", "div", "Holds the bar and its options."),
			Anatomy("(positioner)", "div[popover=manual][role=toolbar]", "The popover element fixed to the bottom of the page."),
			Anatomy("ActionBarSelection", "output", "Tells how many items are selected."),
			Anatomy("ActionBarSelectionCount", "span", "The number of checked items, kept current."),
			Anatomy("ActionBarSeparator", "span[role=separator]", "A line between groups of actions."),
			Anatomy("ActionBarCloseTrigger", "button", "Unchecks the items and hides the bar."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus between the page and the bar's actions."),
			Keystroke("Escape", "Inside the bar, unchecks the items and hides it."),
		},
		Accessibility: []string{
			"The bar is a toolbar labelled \"Actions\" unless given another label.",
			"The selection is a live region, so screen readers announce the count as it changes.",
			"The bar is a manual popover: it stays while people check more items, and does not trap focus.",
		},
	})
}

func basicActionBar() IsComponent {
	return Stack(
		Checkbox(Text("report.pdf")).Name("files").Value("report.pdf"),
		Checkbox(Text("photo.jpg")).Name("files").Value("photo.jpg"),
		Checkbox(Text("notes.txt")).Name("files").Value("notes.txt"),
		ActionBar("file-actions",
			ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
			ActionBarSeparator(),
			Button(Text("Share")).Type(ButtonTypeButton),
			Button(Text("Delete")).Type(ButtonTypeButton),
			ActionBarCloseTrigger(),
		).Selection("files"),
	).Gap(2)
}

func actionBarPlacements() IsComponent {
	return Stack(
		Checkbox(Text("Show the bar at the start corner")).Name("start-files").Value("Show the bar at the start corner"),
		ActionBar("start-actions",
			ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
			ActionBarCloseTrigger(),
		).Selection("start-files").PlacementBottomStart(),
		Checkbox(Text("Show the bar at the end corner")).Name("end-files").Value("Show the bar at the end corner"),
		ActionBar("end-actions",
			ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
			ActionBarCloseTrigger(),
		).Selection("end-files").PlacementBottomEnd(),
	).Gap(2)
}

// playedActionBar is the action bar of the playground.
func playedActionBar() *ActionBarRootComponent {
	return ActionBar("playground-actions",
		ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
		ActionBarSeparator(),
		Button(Text("Share")).Type(ButtonTypeButton),
		ActionBarCloseTrigger(),
	).Selection("playground-files")
}

// actionBarFrame puts the checkboxes the bar counts above it.
func actionBarFrame(bar *ActionBarRootComponent) IsComponent {
	return Stack(
		Checkbox(Text("Check me to show the bar")).Name("playground-files").Value("first"),
		Checkbox(Text("And me")).Name("playground-files").Value("second"),
		bar,
	).Gap(2)
}
