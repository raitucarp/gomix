package number_input

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// trigger renders a step button: out of the tab order, since the arrow
// keys do its job from the field, and hidden until the script runs.
func trigger(part string, label string, theGlyph ui.GlyphName, binding behavior.ScriptBinding) *element.HtmlElement {
	indicator := glyph.Render(theGlyph)
	button := element.Button(indicator).Type(element.ButtonTypeButton).Element()
	recipe.Part(button, part)
	button.Aria("label", label)
	button.AddAttribute("tabindex", "-1")
	button.AddAttributeBool("hidden")
	binding.Bind(button)
	return button
}

// triggerGlyphs are the glyphs of the increment and decrement buttons in
// each layout.
var triggerGlyphs = map[Layout][2]ui.GlyphName{
	Stacked: {ui.GlyphChevronUp, ui.GlyphChevronDown},
	Stepper: {ui.GlyphPlus, ui.GlyphMinus},
}
