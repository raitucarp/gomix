package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// RadioItemGroupComponent is a set of radio items of which one is chosen.
type RadioItemGroupComponent struct {
	element *element.HtmlElement
	items   []*RadioItemComponent
}

// RadioItemGroup renders a set of radio items. Choosing one unchecks the
// others.
func RadioItemGroup(children ...components.IsComponent) *RadioItemGroupComponent {
	element := element.Div().Element()
	recipe.Part(element, partRadioItemGroup)
	element.Role("group")
	group := &RadioItemGroupComponent{element: element}
	for _, child := range children {
		if item, isRadio := child.(*RadioItemComponent); isRadio {
			group.items = append(group.items, item)
		}
		element.Children(child.Element())
	}
	return group
}

// Value chooses the radio item with value when the page loads.
func (group *RadioItemGroupComponent) Value(value string) *RadioItemGroupComponent {
	for _, item := range group.items {
		if item.value == value {
			item.element.Aria("checked", "true")
		} else {
			item.element.Aria("checked", "false")
		}
	}
	return group
}

// Label names the group for assistive technology, when no item group
// label shows its name.
func (group *RadioItemGroupComponent) Label(label string) *RadioItemGroupComponent {
	group.element.Aria("label", label)
	return group
}

// Element returns the group's element.
func (group *RadioItemGroupComponent) Element() *element.HtmlElement { return group.element }
