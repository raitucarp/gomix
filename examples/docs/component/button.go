package component

func init() {
	Register(ComponentPage{
		Name:        "Button",
		Summary:     "A control that starts an action, submits a form or opens something on the page.",
		AlsoKnownAs: []string{"Push button", "Invoker (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicButton),
			Demonstrate("Variants", buttonVariants),
			Demonstrate("Sizes", buttonSizes),
			Demonstrate("Palettes", buttonPalettes),
			Demonstrate("With icons", buttonWithIcons),
			Demonstrate("Loading", loadingButtons),
			Demonstrate("Disabled", disabledButtons),
			Demonstrate("As a link", buttonAsLink),
			Demonstrate("Opening a dialog without JavaScript", buttonInvoker),
		},
		Parts: []AnatomyPart{
			Anatomy("Button", "button", "The control; a link when it is rendered AsLink."),
			Anatomy("Start and end icons", "svg", "Decorative icons before and after the label."),
			Anatomy("Spinner", "span", "Shown while the button is loading, over the label or beside the loading text."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Activates the focused button."),
			Keystroke("Tab", "Moves focus to the next control."),
		},
		Accessibility: []string{
			"Buttons are native button elements of type button, so they are focusable and announced as buttons without extra attributes; Type changes them into submit or reset buttons.",
			"A loading button is disabled and marked aria-busy; its label stays in place, hidden, so the button keeps its name and its width.",
			"Icons are hidden from assistive technology. A button with only an icon is an IconButton, which requires a label.",
			"Command and CommandFor use the browser's invoker commands: a button opens a dialog or popover with no script at all.",
		},
	})
}

func basicButton() IsComponent {
	return Button(Text("Save changes"))
}

func buttonVariants() IsComponent {
	return Div(
		Button(Text("Solid")).VariantSolid(),
		Button(Text("Subtle")).VariantSubtle(),
		Button(Text("Surface")).VariantSurface(),
		Button(Text("Outline")).VariantOutline(),
		Button(Text("Ghost")).VariantGhost(),
		Button(Text("Plain")).VariantPlain(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func buttonSizes() IsComponent {
	return Div(
		Button(Text("2xs")).Size2xs(),
		Button(Text("Extra small")).SizeExtraSmall(),
		Button(Text("Small")).SizeSmall(),
		Button(Text("Medium")).SizeMedium(),
		Button(Text("Large")).SizeLarge(),
		Button(Text("Extra large")).SizeExtraLarge(),
		Button(Text("2xl")).Size2xl(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func buttonPalettes() IsComponent {
	return Div(
		Button(Text("Gray")).PaletteGray(),
		Button(Text("Red")).PaletteRed(),
		Button(Text("Green")).PaletteGreen(),
		Button(Text("Blue")).PaletteBlue(),
		Button(Text("Teal")).PaletteTeal(),
		Button(Text("Purple")).PalettePurple(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func buttonWithIcons() IsComponent {
	return Div(
		Button(Text("Upload")).StartIcon(RenderGlyph(GlyphUpload)),
		Button(Text("Next")).EndIcon(RenderGlyph(GlyphChevronRight)).VariantOutline(),
		Button(Text("Add to favourites")).StartIcon(RenderGlyph(GlyphStar)).VariantSubtle().PaletteOrange(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func loadingButtons() IsComponent {
	return Div(
		Button(Text("Save")).Loading(),
		Button(Text("Save")).Loading().LoadingText("Saving…").VariantOutline(),
		Button(Text("Continue")).Loading().LoadingText("Checking").SpinnerPlacementEnd().VariantSubtle(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func disabledButtons() IsComponent {
	return Div(
		Button(Text("Solid")).Disabled(),
		Button(Text("Outline")).VariantOutline().Disabled(),
		Button(Text("Link")).AsLink("/").VariantGhost().Disabled(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func buttonAsLink() IsComponent {
	return Button(Text("Read the guide")).AsLink("/").EndIcon(RenderGlyph(GlyphChevronRight)).VariantOutline()
}

func buttonInvoker() IsComponent {
	content := Div(
		P(Text("Opened by the browser, with no script.")),
		Button(Text("Close")).CommandFor("button-dialog").CommandClose().VariantOutline(),
	).Element().Style(CssGrid(), Gap(4))

	return Div(
		Button(Text("Open dialog")).CommandFor("button-dialog").CommandShowModal(),
		HtmlDialog(content).Element().Id("button-dialog"),
	)
}
