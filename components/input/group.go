package input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// GroupComponent is an input with its addons and elements.
type GroupComponent struct {
	element *element.HtmlElement
	input   *RootComponent
}

// Group renders an input with addons attached to its sides and elements
// drawn inside it. Pass them in reading order around one Input: addons and
// elements given before it go at its start, those after it at its end.
// Any other child is placed as it comes.
func Group(children ...components.IsComponent) *GroupComponent {
	group := &GroupComponent{element: element.Div().Element()}
	recipe.Part(group.element, partGroup)
	control := element.Div().Element()
	recipe.Part(control, partControl)

	var before, after []*element.HtmlElement
	var starts, ends []*element.HtmlElement
	for _, child := range children {
		switch part := child.(type) {
		case *RootComponent:
			if group.input == nil {
				group.input = part
				continue
			}
		case *StartElementComponent:
			starts = append(starts, part.element)
			continue
		case *EndElementComponent:
			ends = append(ends, part.element)
			continue
		}
		if group.input == nil {
			before = append(before, child.Element())
		} else {
			after = append(after, child.Element())
		}
	}

	for _, element := range before {
		markSide(element, "start")
		group.element.Children(element)
	}
	for _, element := range starts {
		control.Children(element)
	}
	if group.input != nil {
		control.Children(group.input.element)
		markInput(group.input.element, "data-attached-start", len(before) > 0)
		markInput(group.input.element, "data-attached-end", len(after) > 0)
		markInput(group.input.element, "data-start-element", len(starts) > 0)
		markInput(group.input.element, "data-end-element", len(ends) > 0)
	}
	for _, element := range ends {
		control.Children(element)
	}
	group.element.Children(control)
	for _, element := range after {
		markSide(element, "end")
		group.element.Children(element)
	}
	return group
}

// markSide records which side of the input an addon is attached to.
func markSide(element *element.HtmlElement, side string) {
	if element.GetData("scope") == recipe.Name() && element.GetData("part") == partAddon {
		element.AddAttribute("data-side", side)
	}
}

// markInput sets a boolean attribute on the input when on is true.
func markInput(input *element.HtmlElement, key string, on bool) {
	if on {
		input.AddAttributeBool(key)
	}
}

// Element returns the group's element.
func (group *GroupComponent) Element() *element.HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *components.Comp { return &components.Comp{El: group.element} }
