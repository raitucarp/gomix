package collapsible

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// IndicatorComponent is the chevron that shows whether the collapsible is
// open.
type IndicatorComponent struct {
	element *element.HtmlElement
}

// Indicator renders a chevron that points down when the collapsible is
// closed and up when it is open. It is hidden from assistive technology,
// which announces the state of the details element itself.
func Indicator() *IndicatorComponent {
	element := glyph.Render(ui.GlyphChevronDown)
	recipe.Part(element, partIndicator)
	return &IndicatorComponent{element: element}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *element.HtmlElement { return indicator.element }
