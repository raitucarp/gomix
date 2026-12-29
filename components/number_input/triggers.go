package number_input

// trigger renders a step button: out of the tab order, since the arrow
// keys do its job from the field, and hidden until the script runs.
func trigger(part string, label string, glyph GlyphName, binding ScriptBinding) *HtmlElement {
	indicator := GlyphRender(glyph)
	button := Button(indicator).Type(ButtonTypeButton).Element()
	recipe.Part(button, part)
	button.Aria("label", label)
	button.AddAttribute("tabindex", "-1")
	button.AddAttributeBool("hidden")
	binding.Bind(button)
	return button
}

// triggerGlyphs are the glyphs of the increment and decrement buttons in
// each layout.
var triggerGlyphs = map[Layout][2]GlyphName{
	Stacked: {GlyphChevronUp, GlyphChevronDown},
	Stepper: {GlyphPlus, GlyphMinus},
}
