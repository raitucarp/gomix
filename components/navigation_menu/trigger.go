package navigationmenu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the button that opens an entry's panel.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders an entry's button, followed by a chevron that turns
// while its panel is open.
func Trigger(children ...components.IsComponent) *TriggerComponent {
	tag := element.Button().Element()
	recipe.Part(tag, partTrigger)
	tag.AddAttribute("type", "button")
	tag.AriaExpanded(false)
	tag.AddAttribute("data-state", "closed")
	behavior.RovingItem(tag)
	triggerBinding.Bind(tag)
	for _, child := range children {
		tag.Children(child.Element())
	}
	indicator := glyph.Render(ui.GlyphChevronDown)
	recipe.Part(indicator, partTriggerIndicator)
	tag.Children(indicator)
	return &TriggerComponent{element: tag}
}

// Current marks the entry as holding the page the reader is on, as when one
// of its panel's links is current, so the bar shows where the reader is
// while the panel is shut.
func (trigger *TriggerComponent) Current() *TriggerComponent {
	trigger.element.AriaCurrentItem()
	return trigger
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }
