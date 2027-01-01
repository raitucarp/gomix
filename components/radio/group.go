package radio

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
	"strings"
)

// GroupComponent is a set of radios of which one is selected.
type GroupComponent struct {
	element *element.HtmlElement
	items   []*RootComponent
}

// Group renders radios as one radio group, in a column unless Orientation
// says otherwise. The radios share a name derived from their values until
// Name sets one. Name the group with the legend of a Fieldset around it,
// or with a Field.
func Group(items ...*RootComponent) *GroupComponent {
	group := &GroupComponent{element: element.Div().Element(), items: items}
	group.element.Role("radiogroup")
	recipe.Part(group.element, ui.RootPart)
	group.element.AddAttribute("data-orientation", string(ui.OrientationVertical))
	for _, item := range items {
		group.element.Children(item.element)
	}
	group.Name(groupName(items))
	return group
}

// groupName names the radios so the browser selects one at a time. It is
// derived from their values, so it is stable across renders.
func groupName(items []*RootComponent) string {
	values := make([]string, len(items))
	for index, item := range items {
		values[index] = item.input.GetAttribute("value")
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(values, "\x00")))
	return "gomix-radio-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// Name sets the name the selected value is submitted under.
func (group *GroupComponent) Name(name string) *GroupComponent {
	for _, item := range group.items {
		item.input.AddAttribute("name", name)
	}
	return group
}

// DefaultValue selects the radio with the given value when the page loads.
func (group *GroupComponent) DefaultValue(value string) *GroupComponent {
	for _, item := range group.items {
		if item.input.GetAttribute("value") == value {
			item.Checked()
		}
	}
	return group
}

// Orientation lays the radios out in a column (vertical, the default) or a
// row (horizontal).
func (group *GroupComponent) Orientation(orientation behavior.Orientation) *GroupComponent {
	group.element.AddAttribute("data-orientation", string(orientation))
	return group
}

// Required makes the form refuse to submit until a radio is selected.
func (group *GroupComponent) Required() *GroupComponent {
	group.element.Aria("required", "true")
	for _, item := range group.items {
		item.input.AddAttributeBool("required")
	}
	return group
}

// Disabled disables every radio of the group.
func (group *GroupComponent) Disabled() *GroupComponent {
	group.element.AddAttributeBool("data-disabled")
	group.element.Aria("disabled", "true")
	for _, item := range group.items {
		item.Disabled()
	}
	return group
}

// ReadOnly keeps the selection while still submitting it.
func (group *GroupComponent) ReadOnly() *GroupComponent {
	group.element.AddAttributeBool("data-readonly")
	group.element.Aria("readonly", "true")
	for _, item := range group.items {
		behavior.CheckableReadOnly(item.input)
		item.input.RemoveAttribute("aria-readonly")
	}
	return group
}

// Invalid marks the group as wrong: the circles turn red and assistive
// technology announces it.
func (group *GroupComponent) Invalid() *GroupComponent {
	group.element.AddAttributeBool("data-invalid")
	group.element.Aria("invalid", "true")
	return group
}

// Variant sets the radios' look.
func (group *GroupComponent) Variant(variant Variant) *GroupComponent {
	recipe.Set(group.element, ui.KeyVariant, string(variant))
	return group
}

// Size sets the size of the circles and labels.
func (group *GroupComponent) Size(size Size) *GroupComponent {
	recipe.Set(group.element, ui.KeySize, string(size))
	return group
}

// Palette sets the colour of the selected circle and the focus ring.
func (group *GroupComponent) Palette(palette ui.Palette) *GroupComponent {
	ui.SetPalette(group.element, palette)
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *element.HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *components.Comp { return &components.Comp{El: group.element} }
