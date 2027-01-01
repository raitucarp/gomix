package component

import "github.com/raitucarp/gomix/element"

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
		Playground: Play(playedTour, tourFrame),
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
	).Id("basic-tour")
	return Stack(
		HStack(
			Button(Text("Search")).VariantSubtle().PaletteGray().SizeSmall().Component().Id("tour-search"),
			Button(Text("New")).VariantSubtle().PaletteGray().SizeSmall().Component().Id("tour-new"),
			Button(Text("Help")).VariantSubtle().PaletteGray().SizeSmall().Component().Id("tour-help"),
		).Gap(2).Component().P(2).RoundedLg().Border().BorderColor(TokenEdge),
		TourTrigger(welcome, Text("Take the tour")),
		welcome,
	).Gap(4).AlignStart()
}

func tourPlacement() IsComponent {
	placements := Tour(
		TourStep("#placement-target", TourTitle(Text("Above")), TourDescription(Text("PlacementTop."))).PlacementTop(),
		TourStep("#placement-target", TourTitle(Text("To the right")), TourDescription(Text("PlacementRight."))).PlacementRight(),
		TourStep("#placement-target", TourTitle(Text("Below")), TourDescription(Text("PlacementBottom, the default."))),
		TourStep("#placement-target", TourTitle(Text("To the left")), TourDescription(Text("PlacementLeft."))).PlacementLeft(),
	).Id("placement-tour").SizeSmall()
	return Stack(
		LayoutTile("Target").Component().Id("placement-target"),
		TourTrigger(placements, Text("Show the placements")),
		placements,
	).Gap(4).AlignCenter()
}

func tourSizes() IsComponent {
	small, large, green := SizesTour("small-tour").SizeSmall(), SizesTour("large-tour").SizeLarge(), SizesTour("green-tour").PaletteGreen()
	return Stack(
		LayoutTile("Target").Component().Id("sizes-target"),
		HStack(
			TourTrigger(small, Text("Small")),
			TourTrigger(large, Text("Large")),
			TourTrigger(green, Text("Green")),
		).Gap(2),
		small, large, green,
	).Gap(4).AlignStart()
}

// SizesTour is the two-step tour the sizes and palettes example restyles;
// identifier is its id, unique on the page.
func SizesTour(identifier string) *TourRootComponent {
	return Tour(
		TourStep("#sizes-target", TourTitle(Text("A step")), TourDescription(Text("Steps come in three widths, and take the palette's colour for their buttons."))),
		TourStep("#sizes-target", TourTitle(Text("Another step")), TourDescription(Text("Back and Finish appear as the tour goes on."))),
	).Id(element.ElementIdentifier(identifier))
}

// playedTour is the tour of the playground.
func playedTour() *TourRootComponent {
	return Tour(
		TourStep("#playground-search",
			TourTitle(Text("Search")),
			TourDescription(Text("Find any page, person or file from here.")),
		),
		TourStep("#playground-help",
			TourTitle(Text("Help")),
			TourDescription(Text("Guides and support are always one click away.")),
		).PlacementBottomEnd(),
	).Id("playground-tour")
}

// tourFrame is the toolbar the tour walks through, and its trigger.
func tourFrame(tour *TourRootComponent) IsComponent {
	return Stack(
		HStack(
			Button(Text("Search")).VariantSubtle().PaletteGray().SizeSmall().Component().Id("playground-search"),
			Button(Text("Help")).VariantSubtle().PaletteGray().SizeSmall().Component().Id("playground-help"),
		).Gap(2).Component().P(2).RoundedLg().Border().BorderColor(TokenEdge),
		TourTrigger(tour, Text("Take the tour")),
		tour,
	).Gap(4).AlignStart()
}
