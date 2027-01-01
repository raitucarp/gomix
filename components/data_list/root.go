package data_list

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a data list.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a data list of items.
func Root(items ...*ItemComponent) *RootComponent {
	list := &RootComponent{element: element.Dl().Element()}
	recipe.Part(list.element, ui.RootPart)
	for _, item := range items {
		list.element.Children(item.element)
	}
	return list
}

// Variant sets the data list's look.
func (list *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(list.element, ui.KeyVariant, string(variant))
	return list
}

// Size sets the data list's size.
func (list *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(list.element, ui.KeySize, string(size))
	return list
}

// Orientation stacks each label above its value (vertical, the default)
// or puts it beside the value (horizontal).
func (list *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	recipe.Set(list.element, ui.KeyOrientation, string(orientation))
	return list
}

// Divided draws a line between items.
func (list *RootComponent) Divided() *RootComponent {
	recipe.Set(list.element, keyDivided, dividedOn)
	return list
}

// Element returns the data list's element.
func (list *RootComponent) Element() *element.HtmlElement { return list.element }

// Component returns the data list for utility styles.
func (list *RootComponent) Component() *components.Comp { return &components.Comp{El: list.element} }
