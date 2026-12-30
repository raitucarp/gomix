package component

func init() {
	Register(ComponentPage{
		Name:        "Popover",
		Summary:     "A panel of content or controls that opens next to its button and closes when people click elsewhere.",
		AlsoKnownAs: []string{"Popup", "Flyout", "Popover (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPopover),
			Demonstrate("Placements", popoverPlacements),
			Demonstrate("Sizes", popoverSizes),
			Demonstrate("With a form", formPopover),
			Demonstrate("Closed only by its buttons", manualPopover),
		},
		Parts: []AnatomyPart{
			Anatomy("Popover", "div", "Holds the trigger and the popover, and the popover's options."),
			Anatomy("PopoverTrigger", "button", "Opens and closes the popover through popovertarget."),
			Anatomy("PopoverContent", "div[popover]", "The popover element, anchored to the trigger, holding the panel."),
			Anatomy("PopoverArrow", "div", "Points from the panel to the trigger."),
			Anatomy("PopoverHeader", "div", "Holds the title and description."),
			Anatomy("PopoverTitle", "h2", "Names the popover."),
			Anatomy("PopoverDescription", "p", "Describes the popover."),
			Anatomy("PopoverBody", "div", "The popover's main content."),
			Anatomy("PopoverFooter", "div", "Holds the actions."),
			Anatomy("PopoverCloseTrigger", "button", "Closes the popover."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the trigger, opens or closes the popover."),
			Keystroke("Tab", "Moves focus from the trigger into the popover and on through the page."),
			Keystroke("Escape", "Closes the popover and returns focus to the trigger."),
		},
		Accessibility: []string{
			"The popover is a native popover element: the browser closes it on Escape or a click outside and puts it in the top layer.",
			"The trigger tells assistive technology that it opens a dialog and whether it is open.",
			"CSS anchor positioning places the panel and moves it to the other side when there is no room; a small script places it where browsers lack anchor positioning.",
		},
	})
}

func basicPopover() IsComponent {
	return Popover("share-popover",
		PopoverTrigger(Text("Share")),
		PopoverContent(
			PopoverArrow(),
			PopoverHeader(
				PopoverTitle(Text("Share this page")),
				PopoverDescription(Text("Anyone with the link can view it.")),
			),
			PopoverBody(Text("gomix.example/pages/42")),
			PopoverCloseTrigger(),
		),
	)
}

func popoverPlacements() IsComponent {
	return Wrap(
		NotePopover("popover-top", "Top").PlacementTop(),
		NotePopover("popover-bottom", "Bottom").PlacementBottom(),
		NotePopover("popover-left", "Left").PlacementLeft(),
		NotePopover("popover-right", "Right").PlacementRight(),
		NotePopover("popover-bottom-start", "Bottom start").PlacementBottomStart(),
		NotePopover("popover-top-end", "Top end").PlacementTopEnd(),
	).Gap(3).JustifyCenter().Component().Py(12)
}

func popoverSizes() IsComponent {
	return Wrap(
		NotePopover("popover-extra-small", "Extra small").SizeExtraSmall(),
		NotePopover("popover-small", "Small").SizeSmall(),
		NotePopover("popover-medium", "Medium").SizeMedium(),
		NotePopover("popover-large", "Large").SizeLarge(),
	).Gap(3)
}

func formPopover() IsComponent {
	return Popover("rename-popover",
		PopoverTrigger(Text("Rename")),
		PopoverContent(
			PopoverHeader(PopoverTitle(Text("Rename file"))),
			PopoverBody(
				Field(
					FieldLabel(Text("Name")),
					Input().Name("file-name").Value("report.pdf"),
				),
			),
			PopoverCloseTrigger(),
		),
	).SizeMedium()
}

func manualPopover() IsComponent {
	return Popover("cookie-popover",
		PopoverTrigger(Text("Show notice")),
		PopoverContent(
			PopoverBody(Text("This notice stays until you close it, even when you click elsewhere.")),
			PopoverCloseTrigger(),
		),
	).Manual()
}

// NotePopover is the popover the placement and size examples open: a
// trigger labelled label and a short note.
func NotePopover(identifier string, label string) *PopoverRootComponent {
	return Popover(identifier,
		PopoverTrigger(Text(label)),
		PopoverContent(PopoverArrow(), PopoverBody(Text("A short note about this control."))),
	)
}
