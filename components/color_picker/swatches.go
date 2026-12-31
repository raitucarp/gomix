package color_picker

// swatch renders a colour chip over a checkerboard, painted in color.
func swatch(color string) *HtmlElement {
	element := Span().Element()
	recipe.Part(element, partSwatch)
	if color != "" {
		element.Style(TextColor(Literal(color)))
	}
	return element
}

// swatchGroup renders the preset colours as buttons that pick them.
func swatchGroup(colors []string) *HtmlElement {
	element := Div().Element()
	recipe.Part(element, partSwatchGroup)
	element.Role("group")
	element.AriaTranslation("label", Messages.Swatches())
	for _, color := range colors {
		button := Button(swatch(color)).Type(ButtonTypeButton).Element()
		recipe.Part(button, partSwatchTrigger)
		button.AddAttribute("data-value", color)
		button.Aria("label", color)
		swatchTriggerBinding.Bind(button)
		element.Children(button)
	}
	return element
}

// eyeDropperTrigger renders the button that picks a colour from the
// screen, shown only where the browser has an eyedropper.
func eyeDropperTrigger() *HtmlElement {
	element := Button().Type(ButtonTypeButton).Element()
	element.Children(GlyphRender(Pipette))
	recipe.Part(element, partEyeDropper)
	element.AriaTranslation("label", Messages.PickColourFromScreen())
	element.AddAttributeBool("hidden")
	eyeDropperTriggerBinding.Bind(element)
	return element
}
