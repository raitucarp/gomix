package navigationmenu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"hash/fnv"
	"strconv"
	"strings"
	"time"
)

// RootComponent is a navigation menu: a navigation landmark holding the
// list of entries and their panels.
type RootComponent struct {
	element  *element.HtmlElement
	list     *element.HtmlElement
	items    []*ItemComponent
	viewport *element.HtmlElement
	options  menuOptions
	vertical bool
	base     string
}

// Root renders a navigation menu of items. Each panel follows the list in
// the page, so Tab moves from an open panel's trigger into the panel.
func Root(items ...*ItemComponent) *RootComponent {
	list := element.Ul().Element()
	recipe.Part(list, partList)
	behavior.RovingFocus(list, behavior.RovingOptions{Orientation: ui.OrientationHorizontal, NoTypeahead: true})
	element := element.Nav(list).Element()
	recipe.Part(element, ui.RootPart)
	element.AriaTranslation("label", messages.Messages.Main())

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
	placement := ui.PlacementBottomStart
	if menu.vertical {
		placement = ui.PlacementRightStart
	}
	if menu.viewport != nil {
		behavior.Anchor(menu.list, menu.viewport, element.ElementIdentifier(menu.viewport.GetAttribute("id")+"-anchor"), placement)
		return
	}
	for _, item := range menu.items {
		if item.content != nil {
			behavior.Anchor(item.trigger.element, item.content.element, element.ElementIdentifier(item.content.element.GetAttribute("id")+"-trigger"), placement)
		}
	}
}

// update renders the behaviour's options.
func (menu *RootComponent) update() {
	menuData.Attach(menu.element, menu.options)
}

// Viewport puts the panels in one shared box under the list, which
// resizes smoothly from one panel to the next. The panels then open only
// once the page's script runs.
func (menu *RootComponent) Viewport() *RootComponent {
	if menu.viewport != nil {
		return menu
	}
	viewport := element.Div().Element()
	recipe.Part(viewport, partViewport)
	viewport.AddAttribute("popover", "auto")
	viewportBinding.Bind(viewport)
	for _, item := range menu.items {
		if item.content == nil {
			continue
		}
		// The panel moves into the viewport as a plain box: a new element
		// takes over its links, leaving the popover and its anchoring behind.
		old := item.content.element.GetNode()
		old.Parent.RemoveChild(old)
		content := element.Div().Element()
		recipe.Part(content, partContent)
		content.AddAttributeBool("hidden")
		content.AddAttribute("data-state", "closed")
		contentBinding.Bind(content)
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
	recipe.Set(menu.element, ui.KeyOrientation, string(ui.OrientationVertical))
	behavior.RovingFocus(menu.list, behavior.RovingOptions{Orientation: ui.OrientationVertical, NoTypeahead: true})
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
func (menu *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	menu.identify(string(string(id)))
	return menu
}

// Label names the navigation landmark for assistive technology; it is
// "Main" by default.
func (menu *RootComponent) Label(label string) *RootComponent {
	menu.element.Aria("label", label)
	return menu
}

// LabelTranslation names the menu for assistive technology, said in the
// page's language.
func (menu *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	menu.element.AriaTranslation("label", phrase)
	return menu
}

// Variant sets the menu's look.
func (menu *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(menu.element, ui.KeyVariant, string(variant))
	return menu
}

// Size sets the menu's size.
func (menu *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(menu.element, ui.KeySize, string(size))
	return menu
}

// Palette sets the colours of the current link, the open trigger and the
// focus ring.
func (menu *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(menu.element, palette)
	return menu
}

// Element returns the menu's element.
func (menu *RootComponent) Element() *element.HtmlElement { return menu.element }

// Component returns the menu for utility styles.
func (menu *RootComponent) Component() *components.Comp { return &components.Comp{El: menu.element} }
