package empty_state

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// IndicatorComponent is the icon at the top of an empty state.
type IndicatorComponent struct {
	element *element.HtmlElement
}

// Indicator renders an icon that pictures what is missing, hidden from
// assistive technology.
func Indicator(icon components.IsComponent) *IndicatorComponent {
	element := element.Div(icon.Element()).Element()
	recipe.Part(element, partIndicator)
	element.Aria("hidden", "true")
	return &IndicatorComponent{element: element}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *element.HtmlElement { return indicator.element }
