package skeleton

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// TextComponent is a placeholder for a paragraph.
type TextComponent struct {
	element *element.HtmlElement
	lines   []*element.HtmlElement
}

// Text renders a placeholder of lines of text, the last one shorter,
// hidden from assistive technology.
func Text(lines int) *TextComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, partText)
	theElement.Aria("hidden", "true")
	text := &TextComponent{element: theElement}
	for range max(lines, 1) {
		line := element.Div().Element()
		recipe.Part(line, partLine)
		line.AddAttributeBool("data-loading")
		theElement.Children(line)
		text.lines = append(text.lines, line)
	}
	return text.Variant(Variant(recipe.Default(ui.KeyVariant)))
}

// Variant sets how the lines move.
func (text *TextComponent) Variant(variant Variant) *TextComponent {
	for _, line := range text.lines {
		recipe.Set(line, ui.KeyVariant, string(variant))
	}
	return text
}

// Element returns the placeholder's element.
func (text *TextComponent) Element() *element.HtmlElement { return text.element }
