package color_picker

import (
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// area renders the square that sets saturation (across) and brightness
// (up), with its thumb.
func area() *element.HtmlElement {
	thumb := element.Div().Element()
	recipe.Part(thumb, partAreaThumb)
	thumb.RoleSlider()
	thumb.AddAttribute("tabindex", "0")
	thumb.AriaLabelTranslation(messages.Messages.SaturationAndBrightness())
	thumb.AriaValueMinimum(0)
	thumb.AriaValueMaximum(100)
	areaThumbBinding.Bind(thumb)

	element := element.Div(thumb).Element()
	recipe.Part(element, partArea)
	areaBinding.Bind(element)
	return element
}
