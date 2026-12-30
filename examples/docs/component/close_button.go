package component

func init() {
	Register(ComponentPage{
		Name:        "CloseButton",
		Summary:     "A button with a cross that closes a dialog, a popover, an alert or a panel.",
		AlsoKnownAs: []string{"Dismiss button"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCloseButton),
			Demonstrate("Variants", closeButtonVariants),
			Demonstrate("Sizes", closeButtonSizes),
			Demonstrate("Closing a dialog", closeButtonInDialog),
		},
		Parts: []AnatomyPart{
			Anatomy("CloseButton", "button", "An icon button labelled \"Close\"."),
			Anatomy("Icon", "svg", "The close glyph, hidden from assistive technology."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Activates the focused button."),
		},
		Accessibility: []string{
			"The button is labelled \"Close\"; Label names it more precisely, such as \"Close settings\".",
			"Command and CommandFor close a dialog or hide a popover through the browser, with no script.",
		},
	})
}

func basicCloseButton() IsComponent {
	return CloseButton()
}

func closeButtonVariants() IsComponent {
	return HStack(
		CloseButton().VariantGhost(),
		CloseButton().VariantSubtle(),
		CloseButton().VariantOutline(),
		CloseButton().VariantSolid(),
	).Gap(3)
}

func closeButtonSizes() IsComponent {
	return HStack(
		CloseButton().SizeExtraSmall(),
		CloseButton().SizeSmall(),
		CloseButton().SizeMedium(),
		CloseButton().SizeLarge(),
	).Gap(3)
}

func closeButtonInDialog() IsComponent {
	return Box(
		Button(Text("Open settings")).VariantOutline().CommandFor("close-button-dialog").CommandShowModal(),
		Dialog("close-button-dialog",
			DialogContent(
				DialogHeader(
					HStack(
						DialogTitle(Text("Settings")),
						CloseButton().Label("Close settings").CommandFor("close-button-dialog").CommandClose(),
					).JustifyBetween().Gap(8),
				),
			),
		),
	)
}
