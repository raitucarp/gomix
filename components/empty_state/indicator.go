package empty_state

// IndicatorComponent is the icon at the top of an empty state.
type IndicatorComponent struct {
	element *HtmlElement
}

// Indicator renders an icon that pictures what is missing, hidden from
// assistive technology.
func Indicator(icon IsComponent) *IndicatorComponent {
	element := Div(icon.Element()).Element()
	recipe.Part(element, partIndicator)
	element.Aria("hidden", "true")
	return &IndicatorComponent{element: element}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *HtmlElement { return indicator.element }
