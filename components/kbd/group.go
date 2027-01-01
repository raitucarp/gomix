package kbd

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// GroupComponent is a key combination: keys pressed together.
type GroupComponent struct {
	element    *element.HtmlElement
	keys       []*RootComponent
	separators []*element.HtmlElement
}

// Group renders keys as one combination, with a plus sign between them.
// Its options apply to every key.
func Group(keys ...*RootComponent) *GroupComponent {
	theElement := element.Span().Element()
	theElement.ChangeTagName("kbd")
	recipe.Part(theElement, partGroup)
	group := &GroupComponent{element: theElement, keys: keys}
	for index, key := range keys {
		if index > 0 {
			separator := element.Span(element.Text(defaultSeparator)).Element()
			recipe.Part(separator, partSeparator)
			group.separators = append(group.separators, separator)
			theElement.Children(separator)
		}
		theElement.Children(key.element)
	}
	return group
}

// Separator replaces the plus sign written between the keys, for example
// with "then" for keys pressed one after another.
func (group *GroupComponent) Separator(separator string) *GroupComponent {
	for _, theElement := range group.separators {
		node := theElement.GetNode()
		for node.FirstChild != nil {
			node.RemoveChild(node.FirstChild)
		}
		theElement.Children(element.Text(separator))
	}
	return group
}

// Variant sets the look of every key.
func (group *GroupComponent) Variant(variant Variant) *GroupComponent {
	for _, key := range group.keys {
		key.Variant(variant)
	}
	return group
}

// Size sets the size of every key.
func (group *GroupComponent) Size(size Size) *GroupComponent {
	for _, key := range group.keys {
		key.Size(size)
	}
	return group
}

// Palette sets the colours of every key and of the separators.
func (group *GroupComponent) Palette(palette ui.Palette) *GroupComponent {
	ui.SetPalette(group.element, palette)
	for _, key := range group.keys {
		key.Palette(palette)
	}
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *element.HtmlElement { return group.element }
