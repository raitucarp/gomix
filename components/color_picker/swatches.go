package color_picker

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// swatch renders a colour chip over a checkerboard, painted in color.
func swatch(color string) *element.HtmlElement {
	element := element.Span().Element()
	recipe.Part(element, partSwatch)
	if color != "" {
		element.Style(styles.TextColor(value.Literal(color)))
	}
	return element
}

// swatchGroup renders the preset colours as buttons that pick them.
func swatchGroup(colors []string) *element.HtmlElement {
	theElement := element.Div().Element()
	recipe.Part(theElement, partSwatchGroup)
	theElement.Role("group")
	theElement.AriaTranslation("label", messages.Messages.Swatches())
	for _, color := range colors {
		button := element.Button(swatch(color)).Type(element.ButtonTypeButton).Element()
		recipe.Part(button, partSwatchTrigger)
		button.AddAttribute("data-value", color)
		button.Aria("label", color)
		swatchTriggerBinding.Bind(button)
		theElement.Children(button)
	}
	return theElement
}

// eyeDropperTrigger renders the button that picks a colour from the
// screen, shown only where the browser has an eyedropper.
func eyeDropperTrigger() *element.HtmlElement {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	element.Children(glyph.Render(glyph.Pipette))
	recipe.Part(element, partEyeDropper)
	element.AriaTranslation("label", messages.Messages.PickColourFromScreen())
	element.AddAttributeBool("hidden")
	eyeDropperTriggerBinding.Bind(element)
	return element
}
