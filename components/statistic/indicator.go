package statistic

// Words that tell assistive technology which way a value moved.
const (
	increasedText = "Increased by"
	decreasedText = "Decreased by"
)

// IndicatorComponent marks which way a value moved.
type IndicatorComponent struct {
	element *HtmlElement
	text    *HtmlElement
}

// UpIndicator marks a rise, with a green upward arrow and the words
// "Increased by" for assistive technology. Follow it with the amount.
func UpIndicator(children ...IsComponent) *IndicatorComponent {
	return indicator(TrendUp, PaletteGreen, increasedText, children)
}

// DownIndicator marks a fall, with a red downward arrow and the words
// "Decreased by" for assistive technology. Follow it with the amount.
func DownIndicator(children ...IsComponent) *IndicatorComponent {
	return indicator(TrendDown, PaletteRed, decreasedText, children)
}

// indicator renders an arrow glyph in palette, with text read in its
// place, followed by children.
func indicator(arrow GlyphName, palette Palette, text string, children []IsComponent) *IndicatorComponent {
	element := Span().Element()
	recipe.Part(element, partIndicator)
	element.AddAttribute("data-trend", string(arrow))
	SetPalette(element, palette)
	hidden := Span(Text(text + " ")).Element().Style(SrOnly())
	element.Children(GlyphRender(arrow), hidden)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &IndicatorComponent{element: element, text: hidden}
}

// Palette sets the indicator's colour, such as red for a rise in costs.
func (indicator *IndicatorComponent) Palette(palette Palette) *IndicatorComponent {
	SetPalette(indicator.element, palette)
	return indicator
}

// Label replaces the words read in place of the arrow, such as "Costs rose
// by".
func (indicator *IndicatorComponent) Label(text string) *IndicatorComponent {
	node := indicator.text.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	indicator.text.Children(Text(text + " "))
	return indicator
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *HtmlElement { return indicator.element }
