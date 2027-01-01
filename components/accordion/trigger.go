package accordion

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the heading that opens and closes an item.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders an item's heading, followed by its indicator.
func Trigger(children ...components.IsComponent) *TriggerComponent {
	element := element.Summary().Element()
	recipe.Part(element, partTrigger)
	behavior.RovingItem(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	indicator := glyph.Render(ui.GlyphChevronDown)
	recipe.Part(indicator, partIndicator)
	element.Children(indicator)
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }
