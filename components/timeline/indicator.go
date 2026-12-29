package timeline

// IndicatorComponent is an item's mark on the line.
type IndicatorComponent struct {
	element *HtmlElement
}

// Indicator renders an item's mark on the line, holding children such as
// an icon or a number, or a plain dot when there are none. It is
// decorative: put what it means in the item's content.
func Indicator(children ...IsComponent) *IndicatorComponent {
	element := Div().Element()
	recipe.Part(element, partIndicator)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &IndicatorComponent{element: element}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *HtmlElement { return indicator.element }
