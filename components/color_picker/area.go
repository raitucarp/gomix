package color_picker

// area renders the square that sets saturation (across) and brightness
// (up), with its thumb.
func area() *HtmlElement {
	thumb := Div().Element()
	recipe.Part(thumb, partAreaThumb)
	thumb.Role("slider")
	thumb.AddAttribute("tabindex", "0")
	thumb.AriaTranslation("label", Messages.SaturationAndBrightness())
	thumb.Aria("valuemin", "0")
	thumb.Aria("valuemax", "100")
	areaThumbBinding.Bind(thumb)

	element := Div(thumb).Element()
	recipe.Part(element, partArea)
	areaBinding.Bind(element)
	return element
}
