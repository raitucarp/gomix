package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a menu: its button and its list of items.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
}

// Root renders a menu. identifier is the id of its list and must be
// unique on the page. parts are the trigger and the content; the list
// opens below the trigger, aligned to its start.
func Root(identifier element.ElementIdentifier, parts ...components.IsComponent) *RootComponent {
	menu := &RootComponent{element: element.Div().Element(), identifier: string(identifier)}
	recipe.Part(menu.element, ui.RootPart)
	menu.element.AddAttribute("x-data", menuData)
	for _, part := range parts {
		switch part := part.(type) {
		case *TriggerComponent:
			menu.trigger = part
		case *ContentComponent:
			menu.content = part
		}
		menu.element.Children(part.Element())
	}
	if menu.trigger != nil && menu.content != nil {
		menu.content.element.Id(identifier)
		menu.content.element.Aria("labelledby", string(identifier+"-trigger"))
		menu.trigger.element.AddAttribute("popovertarget", string(identifier))
		menu.trigger.element.Aria("controls", string(identifier))
	}
	menu.labelGroups()
	return menu.Placement(ui.PlacementBottomStart)
}

// labelGroups names each item group by its label.
func (menu *RootComponent) labelGroups() {
	behavior.EachPart(menu.element, recipe.Name(), func(part behavior.WiredPart) {
		label := menu.identifier + "-group-" + strconv.Itoa(part.Index)
		switch part.Name {
		case partItemGroup:
			part.SetAttribute("aria-labelledby", label)
		case partItemGroupLabel:
			part.SetAttribute("id", label)
		}
	})
}

// Placement sets where the list sits next to the trigger. It moves to the
// opposite side when there is no room.
func (menu *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	if menu.trigger != nil && menu.content != nil {
		anchor(menu.trigger.element, menu.content.element, menu.identifier, placement)
	}
	return menu
}

// Variant sets how the focused item is marked.
func (menu *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(menu.element, ui.KeyVariant, string(variant))
	return menu
}

// Size sets the menu's size.
func (menu *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(menu.element, ui.KeySize, string(size))
	return menu
}

// Palette sets the colours of the solid variant and the focus ring.
func (menu *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(menu.element, palette)
	return menu
}

// Element returns the menu's element.
func (menu *RootComponent) Element() *element.HtmlElement { return menu.element }

// Component returns the menu for utility styles.
func (menu *RootComponent) Component() *components.Comp { return &components.Comp{El: menu.element} }
