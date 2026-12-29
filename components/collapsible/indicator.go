package collapsible

// IndicatorComponent is the chevron that shows whether the collapsible is
// open.
type IndicatorComponent struct {
	element *HtmlElement
}

// Indicator renders a chevron that points down when the collapsible is
// closed and up when it is open. It is hidden from assistive technology,
// which announces the state of the details element itself.
func Indicator() *IndicatorComponent {
	element := GlyphRender(GlyphChevronDown)
	recipe.Part(element, partIndicator)
	return &IndicatorComponent{element: element}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *HtmlElement { return indicator.element }
