package utility

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ForEachComponent renders a component for each item, or a fallback when
// there are no items.
type ForEachComponent[T any] struct {
	items      []T
	fallback   components.IsComponent
	component  *components.Comp
	components []components.IsComponent
}

func ForEach[T any](items ...T) *ForEachComponent[T] {
	f := &ForEachComponent[T]{
		items:    items,
		fallback: element.Fragment().Element(),
		component: &components.Comp{
			El: element.Fragment().Element(),
		},
	}

	return f
}

func (f *ForEachComponent[T]) Fallback(fallback components.IsComponent) *ForEachComponent[T] {
	f.fallback = fallback
	return f
}

func (f *ForEachComponent[T]) Map(mapFn func(item T, index int) components.IsComponent) *ForEachComponent[T] {
	for index, item := range f.items {
		f.components = append(f.components, mapFn(item, index))
	}
	return f
}

func (f *ForEachComponent[T]) Element() *element.HtmlElement {
	if len(f.items) <= 0 {
		return f.fallback.Element()
	}

	el := element.Fragment().Element()
	for _, comp := range f.components {
		el.Children(comp.Element())
	}

	return el
}
