package navigationmenu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one entry of the menu: a link, or a trigger and the
// panel it opens.
type ItemComponent struct {
	value   string
	element *element.HtmlElement
	trigger *TriggerComponent
	content *ContentComponent
}

// Item renders an entry named value. Give it a Link, or a Trigger and the
// Content it opens.
func Item(value string, children ...components.IsComponent) *ItemComponent {
	element := element.Li().Element()
	recipe.Part(element, partItem)
	element.AddAttribute("data-value", value)
	item := &ItemComponent{value: value, element: element}
	for _, child := range children {
		switch part := child.(type) {
		case *TriggerComponent:
			item.trigger = part
			element.Children(part.element)
		case *ContentComponent:
			item.content = part // the root places it after the list
		case *LinkComponent:
			behavior.RovingItem(part.element)
			element.Children(part.element)
		default:
			element.Children(child.Element())
		}
	}
	return item
}

// connect ties the trigger to its panel: the panel is a popover the
// trigger opens or, in a viewport, the panel the trigger controls.
func (item *ItemComponent) connect(base string, inViewport bool) {
	id := base + "-" + item.value
	content := item.content.element
	content.AddAttribute("id", id)
	content.AddAttribute("data-value", item.value)
	if item.trigger == nil {
		return
	}
	trigger := item.trigger.element
	trigger.AddAttribute("data-value", item.value)
	if inViewport {
		trigger.RemoveAttribute("popovertarget")
		trigger.AriaControls(element.ElementIdentifier(id))
	} else {
		trigger.AddAttribute("popovertarget", id)
	}
}

// Element returns the entry's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
