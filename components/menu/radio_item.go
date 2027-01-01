package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RadioItemComponent is one of a set of options of which one is chosen.
type RadioItemComponent struct {
	value   string
	element *element.HtmlElement
}

// RadioItem renders an option of a radio item group, with a dot when it
// is chosen. value names it for the group's Value. Choosing it keeps the
// menu open.
func RadioItem(value string, children ...components.IsComponent) *RadioItemComponent {
	element := newItem(partItem, "menuitemradio", value, nil)
	element.Children(indicator(ui.GlyphDot))
	appendChildren(element, children)
	element.Aria("checked", "false")
	return &RadioItemComponent{value: value, element: element}
}

// Disabled keeps the item from being chosen or focused.
func (item *RadioItemComponent) Disabled() *RadioItemComponent {
	disable(item.element)
	return item
}

// Element returns the item's element.
func (item *RadioItemComponent) Element() *element.HtmlElement { return item.element }
