package accordion

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
)

// RootComponent is an accordion: the element that holds its items.
type RootComponent struct {
	element  *element.HtmlElement
	items    []*ItemComponent
	base     string
	multiple bool
}

// Root renders an accordion of items. Only one item is open at a time
// unless Multiple is set.
func Root(items ...*ItemComponent) *RootComponent {
	accordion := &RootComponent{element: element.Div().Element(), items: items}
	recipe.Part(accordion.element, ui.RootPart)
	behavior.RovingFocus(accordion.element, behavior.RovingOptions{Orientation: ui.OrientationVertical, NoTypeahead: true})
	for _, item := range items {
		accordion.element.Children(item.element)
	}
	accordion.identify(baseID(items))
	return accordion
}

// baseID names the accordion's elements. It is derived from the item
// values, so it is stable across renders; ID sets it when two accordions
// on a page share their values.
func baseID(items []*ItemComponent) string {
	values := make([]string, len(items))
	for index, item := range items {
		values[index] = item.value
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(values, "\x00")))
	return "gomix-accordion-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// identify names the items' details elements after base, so the browser
// keeps one of them open, and links each trigger and its content by id.
func (accordion *RootComponent) identify(base string) {
	accordion.base = base
	for _, item := range accordion.items {
		if accordion.multiple {
			item.element.RemoveAttribute("name")
		} else {
			item.element.AddAttribute("name", base)
		}
		triggerID := base + "-trigger-" + item.value
		contentID := base + "-content-" + item.value
		item.trigger.element.AddAttribute("id", triggerID)
		item.trigger.element.AriaControls(element.ElementIdentifier(contentID))
		item.content.element.AddAttribute("id", contentID)
		item.content.element.AriaLabelledBy(element.ElementIdentifier(triggerID))
	}
}

// ID names the accordion and its items' elements, which group the items
// and link each trigger to its content. Set it when two accordions on one
// page have the same item values: the browser keeps one item open among
// all details elements that share a name.
func (accordion *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	accordion.element.AddAttribute("id", string(id))
	accordion.identify(string(id))
	return accordion
}

// Multiple lets several items be open at once.
func (accordion *RootComponent) Multiple() *RootComponent {
	accordion.multiple = true
	accordion.identify(accordion.base)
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
	recipe.Set(accordion.element, ui.KeyVariant, string(variant))
	return accordion
}

// Size sets the accordion's size.
func (accordion *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(accordion.element, ui.KeySize, string(size))
	return accordion
}

// Palette sets the colours of the accordion's focus ring.
func (accordion *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(accordion.element, palette)
	return accordion
}

// Element returns the accordion's element.
func (accordion *RootComponent) Element() *element.HtmlElement { return accordion.element }

// Component returns the accordion for utility styles.
func (accordion *RootComponent) Component() *components.Comp {
	return &components.Comp{El: accordion.element}
}
