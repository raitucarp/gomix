package component

func init() {
	Register(ComponentPage{
		Name:        "Drawer",
		Summary:     "A panel that slides in from an edge of the window, for navigation, filters or details beside the page.",
		AlsoKnownAs: []string{"Sheet", "Side panel", "Off-canvas"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicDrawer),
			Demonstrate("Placements", drawerPlacements),
			Demonstrate("Sizes", drawerSizes),
			Demonstrate("Kept open on outside clicks", persistentDrawer),
		},
		Parts: []AnatomyPart{
			Anatomy("Drawer", "div", "Holds the trigger and the drawer, and the drawer's options."),
			Anatomy("DrawerTrigger", "button", "Opens the drawer with the show-modal command."),
			Anatomy("DrawerBackdrop", "(none)", "Dims the page behind the drawer through its ::backdrop."),
			Anatomy("DrawerContent", "dialog", "The dialog element on the edge, holding the panel."),
			Anatomy("DrawerHeader", "div", "Holds the title and description."),
			Anatomy("DrawerTitle", "h2", "Names the drawer."),
			Anatomy("DrawerDescription", "p", "Describes the drawer."),
			Anatomy("DrawerBody", "div", "The drawer's main content, which scrolls."),
			Anatomy("DrawerFooter", "div", "Holds the actions."),
			Anatomy("DrawerActionTrigger", "button", "An action that closes the drawer."),
			Anatomy("DrawerCloseTrigger", "button", "The close button in the corner."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the trigger, opens the drawer and moves focus into it."),
			Keystroke("Tab, Shift Tab", "Moves focus between the drawer's controls; the page behind stays out of reach."),
			Keystroke("Escape", "Closes the drawer and returns focus to the trigger."),
		},
		Accessibility: []string{
			"A drawer is a modal dialog element placed on an edge, so it traps focus and returns it like a dialog.",
			"Start and end follow the writing direction: in right-to-left pages the start drawer opens on the right.",
			"The title labels the drawer and the description describes it.",
		},
	})
}

func basicDrawer() IsComponent {
	return Drawer("filters",
		DrawerTrigger(Text("Filters")),
		DrawerBackdrop(),
		DrawerContent(
			DrawerHeader(
				DrawerTitle(Text("Filters")),
				DrawerDescription(Text("Narrow down the products shown.")),
			),
			DrawerBody(Text("Colour, size and price filters go here.")),
			DrawerFooter(
				DrawerActionTrigger(Text("Reset")),
				DrawerActionTrigger(Text("Show results")).VariantSolid(),
			),
			DrawerCloseTrigger(),
		),
	).SizeSmall()
}

func drawerPlacements() IsComponent {
	return Wrap(
		EdgeDrawer("drawer-start", "Start").PlacementStart(),
		EdgeDrawer("drawer-end", "End").PlacementEnd(),
		EdgeDrawer("drawer-top", "Top").PlacementTop(),
		EdgeDrawer("drawer-bottom", "Bottom").PlacementBottom(),
	).Gap(3)
}

func drawerSizes() IsComponent {
	return Wrap(
		EdgeDrawer("drawer-extra-small", "Extra small").SizeExtraSmall(),
		EdgeDrawer("drawer-small", "Small").SizeSmall(),
		EdgeDrawer("drawer-medium", "Medium").SizeMedium(),
		EdgeDrawer("drawer-large", "Large").SizeLarge(),
		EdgeDrawer("drawer-extra-large", "Extra large").SizeExtraLarge(),
		EdgeDrawer("drawer-full", "Full").SizeFull(),
	).Gap(3)
}

func persistentDrawer() IsComponent {
	return Drawer("checkout-drawer",
		DrawerTrigger(Text("Checkout")),
		DrawerBackdrop(),
		DrawerContent(
			DrawerHeader(DrawerTitle(Text("Checkout"))),
			DrawerBody(Text("Clicking outside does not close this drawer; use the buttons or Escape.")),
			DrawerFooter(DrawerActionTrigger(Text("Done")).VariantSolid()),
			DrawerCloseTrigger(),
		),
	).PreventLightDismiss()
}

// EdgeDrawer is the drawer the placement and size examples open.
func EdgeDrawer(identifier string, label string) *DrawerRootComponent {
	return Drawer(identifier,
		DrawerTrigger(Text(label)),
		DrawerBackdrop(),
		DrawerContent(
			DrawerHeader(DrawerTitle(Text(label))),
			DrawerBody(Text("Drawer content.")),
			DrawerCloseTrigger(),
		),
	)
}
