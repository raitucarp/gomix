package accordion

import (
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
)

// RootComponent is an accordion: the element that holds its items.
type RootComponent struct {
	element *HtmlElement
	items   []*ItemComponent
}

// Root renders an accordion of items. Only one item is open at a time
// unless Multiple is set.
func Root(items ...*ItemComponent) *RootComponent {
	accordion := &RootComponent{element: Div().Element(), items: items}
	recipe.Part(accordion.element, RootPart)
	RovingFocus(accordion.element, RovingOptions{Orientation: OrientationVertical, NoTypeahead: true})

	name := groupName(items)
	for _, item := range items {
		item.element.AddAttribute("name", name)
		accordion.element.Children(item.element)
	}
	return accordion
}

// groupName names the items' details elements so the browser keeps one of
// them open. It is derived from the item values, so it is stable across
// renders.
func groupName(items []*ItemComponent) string {
	values := make([]string, len(items))
	for index, item := range items {
		values[index] = item.value
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(values, "\x00")))
	return "gomix-accordion-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// Multiple lets several items be open at once.
func (accordion *RootComponent) Multiple() *RootComponent {
	for _, item := range accordion.items {
		item.element.RemoveAttribute("name")
	}
	return accordion
}

// DefaultValue opens the items with the given values when the page loads.
func (accordion *RootComponent) DefaultValue(values ...string) *RootComponent {
	for _, item := range accordion.items {
		if slices.Contains(values, item.value) {
			item.element.AddAttributeBool("open")
		}
	}
	return accordion
}

// Variant sets the accordion's look.
func (accordion *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(accordion.element, KeyVariant, string(variant))
	return accordion
}

// Size sets the accordion's size.
func (accordion *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(accordion.element, KeySize, string(size))
	return accordion
}

// Palette sets the colours of the accordion's focus ring.
func (accordion *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(accordion.element, palette)
	return accordion
}

// Element returns the accordion's element.
func (accordion *RootComponent) Element() *HtmlElement { return accordion.element }

// Component returns the accordion for utility styles.
func (accordion *RootComponent) Component() *Comp { return &Comp{El: accordion.element} }
