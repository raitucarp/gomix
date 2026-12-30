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
	return Div(
		CloseButton().VariantGhost(),
		CloseButton().VariantSubtle(),
		CloseButton().VariantOutline(),
		CloseButton().VariantSolid(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func closeButtonSizes() IsComponent {
	return Div(
		CloseButton().SizeExtraSmall(),
		CloseButton().SizeSmall(),
		CloseButton().SizeMedium(),
		CloseButton().SizeLarge(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func closeButtonInDialog() IsComponent {
	return Div(
		Button(Text("Open settings")).VariantOutline().CommandFor("close-button-dialog").CommandShowModal(),
		HtmlDialog(
			Div(
				Strong(Text("Settings")),
				CloseButton().Label("Close settings").CommandFor("close-button-dialog").CommandClose(),
			).Element().Style(CssFlex(), ItemsCenter(), JustifyBetween(), Gap(8)),
		).Element().Id("close-button-dialog"),
	)
}
