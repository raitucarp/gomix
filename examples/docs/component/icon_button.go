package component

func init() {
	Register(ComponentPage{
		Name:        "IconButton",
		Summary:     "A square button that shows only an icon, named by a label for assistive technology.",
		AlsoKnownAs: []string{"Icon-only button"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicIconButton),
			Demonstrate("Variants", iconButtonVariants),
			Demonstrate("Sizes", iconButtonSizes),
			Demonstrate("Loading and disabled", iconButtonStates),
			Demonstrate("Opening a popover", iconButtonInvoker),
		},
		Parts: []AnatomyPart{
			Anatomy("IconButton", "button", "The control, labelled with aria-label."),
			Anatomy("Icon", "svg", "The icon, hidden from assistive technology."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Activates the focused button."),
		},
		Accessibility: []string{
			"The label is required: an icon alone does not name a button. It becomes the button's aria-label.",
			"The icon is hidden from assistive technology so the label is announced once.",
		},
	})
}

func basicIconButton() IsComponent {
	return IconButton("Search", RenderGlyph(GlyphSearch))
}

func iconButtonVariants() IsComponent {
	return Div(
		IconButton("Add", RenderGlyph(GlyphPlus)).VariantSolid(),
		IconButton("Add", RenderGlyph(GlyphPlus)).VariantSubtle(),
		IconButton("Add", RenderGlyph(GlyphPlus)).VariantSurface(),
		IconButton("Add", RenderGlyph(GlyphPlus)).VariantOutline(),
		IconButton("Add", RenderGlyph(GlyphPlus)).VariantGhost(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func iconButtonSizes() IsComponent {
	return Div(
		IconButton("Favourite", RenderGlyph(GlyphStar)).SizeExtraSmall(),
		IconButton("Favourite", RenderGlyph(GlyphStar)).SizeSmall(),
		IconButton("Favourite", RenderGlyph(GlyphStar)).SizeMedium(),
		IconButton("Favourite", RenderGlyph(GlyphStar)).SizeLarge(),
		IconButton("Favourite", RenderGlyph(GlyphStar)).SizeExtraLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func iconButtonStates() IsComponent {
	return Div(
		IconButton("Upload", RenderGlyph(GlyphUpload)).Loading(),
		IconButton("Upload", RenderGlyph(GlyphUpload)).VariantOutline().Disabled(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func iconButtonInvoker() IsComponent {
	return Div(
		IconButton("More actions", RenderGlyph(GlyphMore)).VariantOutline().CommandFor("more-actions").CommandTogglePopover(),
		Div(Text("A popover opened by the browser.")).Element().Id("more-actions").Popover(),
	)
}
