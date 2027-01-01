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
	tag := element.Div().Element()
	recipe.Part(tag, partRadioItemGroup)
	tag.RoleGroup()
	group := &RadioItemGroupComponent{element: tag}
	for _, child := range children {
		if item, isRadio := child.(*RadioItemComponent); isRadio {
			group.items = append(group.items, item)
		}
		tag.Children(child.Element())
	}
	return group
}

// Value chooses the radio item with value when the page loads.
func (group *RadioItemGroupComponent) Value(value string) *RadioItemGroupComponent {
	for _, item := range group.items {
		if item.value == value {
			item.element.AriaChecked(true)
		} else {
			item.element.AriaChecked(false)
		}
	}
	return group
}

// Label names the group for assistive technology, when no item group
// label shows its name.
func (group *RadioItemGroupComponent) Label(label string) *RadioItemGroupComponent {
	group.element.AriaLabel(label)
	return group
}

// Element returns the group's element.
func (group *RadioItemGroupComponent) Element() *element.HtmlElement { return group.element }
