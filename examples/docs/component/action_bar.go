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
	return Div(
		fileCheckbox("files", "report.pdf"),
		fileCheckbox("files", "photo.jpg"),
		fileCheckbox("files", "notes.txt"),
		ActionBar("file-actions",
			ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
			ActionBarSeparator(),
			Button(Text("Share")).Type(ButtonTypeButton),
			Button(Text("Delete")).Type(ButtonTypeButton),
			ActionBarCloseTrigger(),
		).Selection("files"),
	).Element().Style(CssGrid(), Gap(2))
}

func actionBarPlacements() IsComponent {
	return Div(
		fileCheckbox("start-files", "Show the bar at the start corner"),
		ActionBar("start-actions",
			ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
			ActionBarCloseTrigger(),
		).Selection("start-files").PlacementBottomStart(),
		fileCheckbox("end-files", "Show the bar at the end corner"),
		ActionBar("end-actions",
			ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
			ActionBarCloseTrigger(),
		).Selection("end-files").PlacementBottomEnd(),
	).Element().Style(CssGrid(), Gap(2))
}

// fileCheckbox is a labelled checkbox the action bar follows by name.
func fileCheckbox(name string, label string) IsComponent {
	return Label(
		Span(
			HtmlInput().Type(CheckboxInputType).Name(name).Value(label),
			Span(Text(label)),
		).Element().Style(CssFlex(), ItemsCenter(), Gap(2)),
	)
}
