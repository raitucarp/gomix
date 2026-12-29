package skeleton

// TextComponent is a placeholder for a paragraph.
type TextComponent struct {
	element *HtmlElement
	lines   []*HtmlElement
}

// Text renders a placeholder of lines of text, the last one shorter,
// hidden from assistive technology.
func Text(lines int) *TextComponent {
	element := Div().Element()
	recipe.Part(element, partText)
	element.Aria("hidden", "true")
	text := &TextComponent{element: element}
	for range max(lines, 1) {
		line := Div().Element()
		recipe.Part(line, partLine)
		line.AddAttributeBool("data-loading")
		element.Children(line)
		text.lines = append(text.lines, line)
	}
	return text.Variant(Variant(recipe.Default(KeyVariant)))
}

// Variant sets how the lines move.
func (text *TextComponent) Variant(variant Variant) *TextComponent {
	for _, line := range text.lines {
		recipe.Set(line, KeyVariant, string(variant))
	}
	return text
}

// Element returns the placeholder's element.
func (text *TextComponent) Element() *HtmlElement { return text.element }
