package toolbar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is any control placed in a toolbar, such as a select or
// another component's button.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item puts a control in the toolbar's focus order without restyling it.
// The control keeps its own parts and look.
func Item(control components.IsComponent) *ItemComponent {
	element := control.Element()
	addClass(element, recipe.ClassOf(partItem))
	behavior.RovingItem(element)
	return &ItemComponent{element: element}
}

// Element returns the control's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
