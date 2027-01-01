package group

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// RootComponent is a group.
type RootComponent struct {
	element *element.HtmlElement
	items   []*element.HtmlElement
}

// Root renders children side by side as a group.
func Root(children ...components.IsComponent) *RootComponent {
	group := &RootComponent{element: element.Div().Element()}
	recipe.Part(group.element, ui.RootPart)
	group.element.Role("group")
	for index, child := range children {
		item := child.Element()
		addClass(item, recipe.ClassOf(partItem))
		item.AddAttribute("data-"+string(keyItemPosition), position(index, len(children)))
		item.AddAttribute("data-"+string(keyItemOrientation), string(ui.OrientationHorizontal))
		group.element.Children(item)
		group.items = append(group.items, item)
	}
	return group
}

// position names where the child at index sits among count children.
func position(index int, count int) string {
	switch {
	case count == 1:
		return positionOnly
	case index == 0:
		return positionFirst
	case index == count-1:
		return positionLast
	default:
		return positionMiddle
	}
}

// Attached joins the children into one block: no gap, shared borders, and
// rounded corners only at the ends.
func (group *RootComponent) Attached() *RootComponent {
	recipe.Set(group.element, keyAttached, "true")
	group.markItems(keyItemAttached, "true")
	return group
}

// Grow makes the group fill its row and each child an equal share of it.
func (group *RootComponent) Grow() *RootComponent {
	recipe.Set(group.element, keyGrow, "true")
	group.markItems(keyItemGrow, "true")
	return group
}

// Orientation lays the children out side by side (the default) or
// stacked.
func (group *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	recipe.Set(group.element, ui.KeyOrientation, string(orientation))
	group.element.Aria("orientation", string(orientation))
	group.markItems(keyItemOrientation, string(orientation))
	return group
}

// Label names the group for assistive technology, as in "Text alignment".
func (group *RootComponent) Label(label string) *RootComponent {
	group.element.Aria("label", label)
	return group
}

// LabelTranslation names the group for assistive technology, said in the
// page's language.
func (group *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	group.element.AriaTranslation("label", phrase)
	return group
}

// markItems sets a variant attribute on every child.
func (group *RootComponent) markItems(key ui.VariantKey, value string) {
	for _, item := range group.items {
		item.AddAttribute("data-"+string(key), value)
	}
}

// Element returns the group's element.
func (group *RootComponent) Element() *element.HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *RootComponent) Component() *components.Comp { return &components.Comp{El: group.element} }
