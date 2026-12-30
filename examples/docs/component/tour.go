package component

func init() {
	Register(ComponentPage{
		Name:        "Tour",
		Summary:     "A guided series of steps, each pointing at a part of the page with a short explanation.",
		AlsoKnownAs: []string{"Product tour", "Walkthrough", "Onboarding tour", "Coach marks"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTour),
			Demonstrate("Placement", tourPlacement),
			Demonstrate("Sizes and palettes", tourSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Tour", "div", "Holds the steps and the spotlight, hidden until the tour starts."),
			Anatomy("TourStep", "div", "One step: a dialog in a popover, placed next to its target."),
			Anatomy("TourTitle", "h2", "A step's heading, which names its dialog."),
			Anatomy("TourDescription", "div", "A step's explanation, which describes its dialog."),
			Anatomy("Spotlight", "div", "Dims the page around the current target."),
			Anatomy("Progress text and buttons", "span, button", "Step 2 of 3, with Back, Next or Finish and a close button."),
			Anatomy("TourTrigger", "button", "Starts the tour; it may sit anywhere on the page."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Right, Arrow Left", "Moves to the next or previous step."),
			Keystroke("Tab", "Moves focus through the step's buttons."),
			Keystroke("Escape", "Ends the tour and returns focus where it was."),
		},
		Accessibility: []string{
			"Each step is a dialog, labelled by its title and described by its description; focus moves into it as it opens.",
			"The spotlight is decorative and hidden from assistive technology; the page under it stays usable.",
			"Ending the tour, by Finish, Skip or Escape, returns focus to the element that had it before.",
			"With StorageKey the reader's progress is kept in the browser, so a finished tour does not start again by itself.",
		},
	})
}

func basicTour() IsComponent {
	welcome := Tour(
		TourStep("#tour-search",
			TourTitle(Text("Search")),
			TourDescription(Text("Find any page, person or file from here.")),
		),
		TourStep("#tour-new",
			TourTitle(Text("Create")),
			TourDescription(Text("Start a document, a board or a project.")),
		),
		TourStep("#tour-help",
			TourTitle(Text("Help")),
			TourDescription(Text("Guides and support are always one click away.")),
		).PlacementBottomEnd(),
		TourStep("",
			TourTitle(Text("You are all set")),
			TourDescription(Text("Take the tour again at any time from the help menu.")),
		),
	).ID("basic-tour")
	return Div(
		tourTargets("tour-search", "tour-new", "tour-help"),
		TourTrigger(welcome, Text("Take the tour")),
		welcome,
	).Element().Style(CssGrid(), Gap(4), JustifyItemsStart())
}

func tourPlacement() IsComponent {
	placements := Tour(
		TourStep("#placement-target", TourTitle(Text("Above")), TourDescription(Text("PlacementTop."))).PlacementTop(),
		TourStep("#placement-target", TourTitle(Text("To the right")), TourDescription(Text("PlacementRight."))).PlacementRight(),
		TourStep("#placement-target", TourTitle(Text("Below")), TourDescription(Text("PlacementBottom, the default."))),
		TourStep("#placement-target", TourTitle(Text("To the left")), TourDescription(Text("PlacementLeft."))).PlacementLeft(),
	).ID("placement-tour").SizeSmall()
	target := Div(Text("Target")).Element().Style(Px(6), Py(4), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceTint))
	target.AddAttribute("id", "placement-target")
	return Div(
		target,
		TourTrigger(placements, Text("Show the placements")),
		placements,
	).Element().Style(CssGrid(), Gap(4), JustifyItemsCenter())
}

func tourSizes() IsComponent {
	tour := func(id string) *TourRootComponent {
		return Tour(
			TourStep("#sizes-target", TourTitle(Text("A step")), TourDescription(Text("Steps come in three widths, and take the palette's colour for their buttons."))),
			TourStep("#sizes-target", TourTitle(Text("Another step")), TourDescription(Text("Back and Finish appear as the tour goes on."))),
		).ID(id)
	}
	small, large, green := tour("small-tour").SizeSmall(), tour("large-tour").SizeLarge(), tour("green-tour").PaletteGreen()
	target := Div(Text("Target")).Element().Style(Px(6), Py(4), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceTint))
	target.AddAttribute("id", "sizes-target")
	return Div(
		target,
		Div(
			TourTrigger(small, Text("Small")),
			TourTrigger(large, Text("Large")),
			TourTrigger(green, Text("Green")),
		).Element().Style(CssFlex(), Gap(2)),
		small, large, green,
	).Element().Style(CssGrid(), Gap(4), JustifyItemsStart())
}

// tourTargets is a row of buttons for the tour to point at.
func tourTargets(ids ...string) IsComponent {
	row := Div().Element().Style(CssFlex(), Gap(2), CssP(2), RoundedLg(), Border(), BorderColor(TokenEdge))
	for index, label := range []string{"Search", "New", "Help"} {
		button := Button(Text(label)).Element().Style(Px(3), Py(1), RoundedMd(), BgColor(TokenSurfaceTint), TextColor(TokenInk), Border(Number(0)))
		button.AddAttribute("id", ids[index])
		button.AddAttribute("type", "button")
		row.Children(button)
	}
	return row
}
