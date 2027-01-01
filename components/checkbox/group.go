package checkbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"slices"
)

// GroupComponent is a set of checkboxes that submit under one name.
type GroupComponent struct {
	element *element.HtmlElement
	items   []*RootComponent
}

// Group renders checkboxes as one group, in a column unless Orientation
// says otherwise. Name the group with the legend of a Fieldset around it.
func Group(items ...*RootComponent) *GroupComponent {
	group := &GroupComponent{element: element.Div().Element(), items: items}
	group.element.Role("group")
	recipe.Part(group.element, partGroup)
	group.element.AddAttribute("data-orientation", string(ui.OrientationVertical))
	for _, item := range items {
		group.element.Children(item.element)
	}
	return group
}

// Name sets the name every checkbox of the group is submitted under.
func (group *GroupComponent) Name(name string) *GroupComponent {
	for _, item := range group.items {
		item.Name(name)
	}
	return group
}

// DefaultValue ticks the checkboxes with the given values when the page
// loads.
func (group *GroupComponent) DefaultValue(values ...string) *GroupComponent {
	for _, item := range group.items {
		if slices.Contains(values, item.input.GetAttribute("value")) {
			item.Checked()
		}
	}
	return group
}

// Orientation lays the checkboxes out in a column (vertical, the default)
// or a row (horizontal).
func (group *GroupComponent) Orientation(orientation behavior.Orientation) *GroupComponent {
	group.element.AddAttribute("data-orientation", string(orientation))
	return group
}

// Disabled disables every checkbox of the group.
func (group *GroupComponent) Disabled() *GroupComponent {
	group.element.AddAttributeBool("data-disabled")
	for _, item := range group.items {
		item.Disabled()
	}
	return group
}

// Invalid marks every checkbox of the group as wrong.
func (group *GroupComponent) Invalid() *GroupComponent {
	group.element.AddAttributeBool("data-invalid")
	for _, item := range group.items {
		item.Invalid()
	}
	return group
}

// Variant sets the look of every checkbox of the group.
func (group *GroupComponent) Variant(variant Variant) *GroupComponent {
	for _, item := range group.items {
		item.Variant(variant)
	}
	return group
}

// Size sets the size of every checkbox of the group.
func (group *GroupComponent) Size(size Size) *GroupComponent {
	for _, item := range group.items {
		item.Size(size)
	}
	return group
}

// Palette sets the colour of every checkbox of the group.
func (group *GroupComponent) Palette(palette ui.Palette) *GroupComponent {
	ui.SetPalette(group.element, palette)
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *element.HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *components.Comp { return &components.Comp{El: group.element} }
