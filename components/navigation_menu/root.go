package navigationmenu

import (
	"hash/fnv"
	"strconv"
	"strings"
	"time"
)

// RootComponent is a navigation menu: a navigation landmark holding the
// list of entries and their panels.
type RootComponent struct {
	element  *HtmlElement
	list     *HtmlElement
	items    []*ItemComponent
	viewport *HtmlElement
	options  menuOptions
	vertical bool
	base     string
}

// Root renders a navigation menu of items. Each panel follows the list in
// the page, so Tab moves from an open panel's trigger into the panel.
func Root(items ...*ItemComponent) *RootComponent {
	list := Ul().Element()
	recipe.Part(list, partList)
	RovingFocus(list, RovingOptions{Orientation: OrientationHorizontal, NoTypeahead: true})
	element := Nav(list).Element()
	recipe.Part(element, RootPart)
	element.Aria("label", "Main")

	menu := &RootComponent{
		element: element, list: list, items: items,
		options: menuOptions{OpenDelay: defaultOpenDelay.Milliseconds(), CloseDelay: defaultCloseDelay.Milliseconds(), Hover: true},
	}
	for _, item := range items {
		list.Children(item.element)
		if item.content != nil {
			element.Children(item.content.element)
		}
	}
	menu.identify(baseID(items))
	menu.update()
	return menu
}

// identify names the panels, ties each trigger to its panel and anchors
// them.
func (menu *RootComponent) identify(base string) {
	menu.base = base
	for _, item := range menu.items {
		if item.content != nil {
			item.connect(base, menu.viewport != nil)
		}
	}
	if menu.viewport != nil {
		menu.viewport.AddAttribute("id", base+"-viewport")
	}
	menu.place()
}

// baseID names the menu's panels. It is derived from the item values, so it
// is stable across renders.
func baseID(items []*ItemComponent) string {
	values := make([]string, len(items))
	for index, item := range items {
		values[index] = item.value
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(values, "\x00")))
	return "gomix-navigation-menu-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// place anchors each panel, or the viewport, to what opens it.
func (menu *RootComponent) place() {
	placement := PlacementBottomStart
	if menu.vertical {
		placement = PlacementRightStart
	}
	if menu.viewport != nil {
		Anchor(menu.list, menu.viewport, menu.viewport.GetAttribute("id")+"-anchor", placement)
		return
	}
	for _, item := range menu.items {
		if item.content != nil {
			Anchor(item.trigger.element, item.content.element, item.content.element.GetAttribute("id")+"-trigger", placement)
		}
	}
}

// update renders the behaviour's options.
func (menu *RootComponent) update() {
	AttachData(menu.element, menuData, menu.options)
}

// Viewport puts the panels in one shared box under the list, which
// resizes smoothly from one panel to the next. The panels then open only
// once the page's script runs.
func (menu *RootComponent) Viewport() *RootComponent {
	if menu.viewport != nil {
		return menu
	}
	viewport := Div().Element()
	recipe.Part(viewport, partViewport)
	viewport.AddAttribute("popover", "auto")
	AttachBinding(viewport, viewportBinding)
	for _, item := range menu.items {
		if item.content == nil {
			continue
		}
		// The panel moves into the viewport as a plain box: a new element
		// takes over its links, leaving the popover and its anchoring behind.
		old := item.content.element.GetNode()
		old.Parent.RemoveChild(old)
		content := Div().Element()
		recipe.Part(content, partContent)
		content.AddAttributeBool("hidden")
		content.AddAttribute("data-state", "closed")
		AttachBinding(content, contentBinding)
		for child := old.FirstChild; child != nil; child = old.FirstChild {
			old.RemoveChild(child)
			content.GetNode().AppendChild(child)
		}
		item.content.element = content
		viewport.Children(content)
	}
	menu.element.Children(viewport)
	menu.viewport = viewport
	menu.options.Viewport = true
	menu.identify(menu.base)
	menu.update()
	return menu
}

// Vertical stacks the entries in a column, as a sidebar; panels open to
// the side and the Up and Down arrow keys move between the entries.
func (menu *RootComponent) Vertical() *RootComponent {
	menu.vertical = true
	recipe.Set(menu.element, KeyOrientation, string(OrientationVertical))
	RovingFocus(menu.list, RovingOptions{Orientation: OrientationVertical, NoTypeahead: true})
	menu.place()
	return menu
}

// OpenOnClick opens the panels only when their trigger is pressed, not
// when the pointer rests on it.
func (menu *RootComponent) OpenOnClick() *RootComponent {
	menu.options.Hover = false
	menu.update()
	return menu
}

// Delays sets how long the pointer rests on a trigger before its panel
// opens, and away from it before the panel closes.
func (menu *RootComponent) Delays(open time.Duration, close time.Duration) *RootComponent {
	menu.options.OpenDelay = open.Milliseconds()
	menu.options.CloseDelay = close.Milliseconds()
	menu.update()
	return menu
}

// ID names the menu's panels, which their triggers address. Set it when
// two menus on one page have the same item values.
func (menu *RootComponent) ID(id string) *RootComponent {
	menu.identify(id)
	return menu
}

// Label names the navigation landmark for assistive technology; it is
// "Main" by default.
func (menu *RootComponent) Label(label string) *RootComponent {
	menu.element.Aria("label", label)
	return menu
}

// Variant sets the menu's look.
func (menu *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(menu.element, KeyVariant, string(variant))
	return menu
}

// Size sets the menu's size.
func (menu *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(menu.element, KeySize, string(size))
	return menu
}

// Palette sets the colours of the current link, the open trigger and the
// focus ring.
func (menu *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(menu.element, palette)
	return menu
}

// Element returns the menu's element.
func (menu *RootComponent) Element() *HtmlElement { return menu.element }

// Component returns the menu for utility styles.
func (menu *RootComponent) Component() *Comp { return &Comp{El: menu.element} }
