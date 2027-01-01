package segmented_control

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a segmented control: the group of options and the
// highlight under the chosen one.
type RootComponent struct {
	element *element.HtmlElement
	items   []*ItemComponent
}

// Root renders a segmented control of items.
func Root(items ...*ItemComponent) *RootComponent {
	control := &RootComponent{element: element.Div().Element(), items: items}
	recipe.Part(control.element, ui.RootPart)
	control.element.Role("radiogroup")
	segmentedControlData.Attach(control.element, nil)

	indicator := element.Span().Element()
	recipe.Part(indicator, partIndicator)
	indicator.AddAttributeBool("hidden")
	indicator.Aria("hidden", "true")
	indicatorBinding.Bind(indicator)
	control.element.Children(indicator)

	name := groupName(items)
	for _, item := range items {
		item.input.AddAttribute("name", name)
		control.element.Children(item.element)
	}
	control.Orientation(ui.OrientationHorizontal)
	return control
}

// groupName names the radios so they form one group, derived from the item
// values so it is stable across renders.
func groupName(items []*ItemComponent) string {
	values := make([]string, len(items))
	for index, item := range items {
		values[index] = item.value
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(values, "\x00")))
	return "gomix-segmented-control-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// Name names the control in the submitted form.
func (control *RootComponent) Name(name string) *RootComponent {
	for _, item := range control.items {
		item.input.AddAttribute("name", name)
	}
	return control
}

// DefaultValue chooses the item with value when the page loads.
func (control *RootComponent) DefaultValue(value string) *RootComponent {
	for _, item := range control.items {
		if item.value == value {
			item.input.AddAttributeBool("checked")
		} else {
			item.input.RemoveAttribute("checked")
		}
	}
	return control
}

// Label names the control for assistive technology, e.g. "View".
func (control *RootComponent) Label(label string) *RootComponent {
	control.element.Aria("label", label)
	return control
}

// Required requires a choice before the form submits.
func (control *RootComponent) Required() *RootComponent {
	if len(control.items) > 0 {
		control.items[0].input.AddAttributeBool("required")
	}
	control.element.Aria("required", "true")
	return control
}

// Disabled disables every item.
func (control *RootComponent) Disabled() *RootComponent {
	for _, item := range control.items {
		item.Disabled()
	}
	control.element.AddAttributeBool("data-disabled")
	return control
}

// Orientation lays the items out in a row (OrientationHorizontal, the
// default) or a column (OrientationVertical).
func (control *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	if orientation != ui.OrientationVertical {
		orientation = ui.OrientationHorizontal
	}
	recipe.Set(control.element, ui.KeyOrientation, string(orientation))
	control.element.Aria("orientation", string(orientation))
	return control
}

// Size sets the control's size.
func (control *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(control.element, ui.KeySize, string(size))
	return control
}

// Element returns the segmented control's element.
func (control *RootComponent) Element() *element.HtmlElement { return control.element }

// Component returns the segmented control for utility styles.
func (control *RootComponent) Component() *components.Comp {
	return &components.Comp{El: control.element}
}
