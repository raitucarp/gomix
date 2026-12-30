package components

import "github.com/raitucarp/gomix/element"

// Each is one component for each item, built by build, which gets the item
// in its own type and its index. It writes no element of its own:
//
//	Stack(Each(stalls, func(stall Stall, index int) IsComponent {
//		return StallCard(stall)
//	}).Empty(Text("No stall is open.")))
func Each[Item any](items []Item, build func(item Item, index int) IsComponent) *EachComponent[Item] {
	return &EachComponent[Item]{items: items, build: build}
}

// EachComponent is the components Each builds.
type EachComponent[Item any] struct {
	items []Item
	build func(item Item, index int) IsComponent
	empty IsComponent
	built *element.HtmlElement
}

// Empty is shown when there are no items.
func (each *EachComponent[Item]) Empty(component IsComponent) *EachComponent[Item] {
	each.empty = component
	return each
}

// Element builds the components once, so every call gets the same element.
func (each *EachComponent[Item]) Element() *element.HtmlElement {
	if each.built != nil {
		return each.built
	}
	children := make([]element.IsElement, 0, len(each.items))
	for index, item := range each.items {
		children = append(children, each.build(item, index))
	}
	if len(children) == 0 && each.empty != nil {
		children = append(children, each.empty)
	}
	each.built = element.Fragment(children...).Element()
	return each.built
}
