package component

func init() {
	Register(ComponentPage{
		Name:        "Toggle",
		Summary:     "A button that stays pressed until it is pressed again, such as bold in a text editor.",
		AlsoKnownAs: []string{"Toggle button", "Press button"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicToggle),
			Demonstrate("Pressed at first", pressedToggle),
			Demonstrate("Variants", toggleVariants),
			Demonstrate("Sizes", toggleSizes),
			Demonstrate("Disabled", disabledToggle),
		},
		Parts: []AnatomyPart{
			Anatomy("Toggle", "button", "The control; aria-pressed tells whether it is pressed."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Presses or releases the focused toggle."),
		},
		Accessibility: []string{
			"The toggle is a native button with aria-pressed, so it is announced as a toggle button and whether it is pressed.",
			"A toggle showing only an icon needs a Label; its name stays the same whether it is pressed or not.",
			"x-model on the toggle binds whether it is pressed to the page's Alpine data.",
		},
	})
}

func basicToggle() IsComponent {
	return Toggle(RenderGlyph(GlyphStar)).Label("Favourite")
}

func pressedToggle() IsComponent {
	return Toggle(RenderGlyph(GlyphStar), Text("Starred")).DefaultPressed().VariantOutline()
}

func toggleVariants() IsComponent {
	return Div(
		Toggle(Text("Ghost")).VariantGhost(),
		Toggle(Text("Outline")).VariantOutline(),
		Toggle(Text("Solid")).VariantSolid().PaletteBlue(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func toggleSizes() IsComponent {
	return Div(
		Toggle(Text("Bold")).SizeExtraSmall().VariantOutline(),
		Toggle(Text("Bold")).SizeSmall().VariantOutline(),
		Toggle(Text("Bold")).SizeMedium().VariantOutline(),
		Toggle(Text("Bold")).SizeLarge().VariantOutline(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func disabledToggle() IsComponent {
	return Toggle(Text("Italic")).VariantOutline().Disabled()
}
