package menu

import "strconv"

// RootComponent is a menu: its button and its list of items.
type RootComponent struct {
	element    *HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
}

// Root renders a menu. identifier is the id of its list and must be
// unique on the page. parts are the trigger and the content; the list
// opens below the trigger, aligned to its start.
func Root(identifier string, parts ...IsComponent) *RootComponent {
	menu := &RootComponent{element: Div().Element(), identifier: identifier}
	recipe.Part(menu.element, RootPart)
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
		menu.content.element.Aria("labelledby", identifier+"-trigger")
		menu.trigger.element.AddAttribute("popovertarget", identifier)
		menu.trigger.element.Aria("controls", identifier)
	}
	menu.labelGroups()
	return menu.Placement(PlacementBottomStart)
}

// labelGroups names each item group by its label.
func (menu *RootComponent) labelGroups() {
	EachPart(menu.element, recipe.Name(), func(part WiredPart) {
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
func (menu *RootComponent) Placement(placement Placement) *RootComponent {
	if menu.trigger != nil && menu.content != nil {
		anchor(menu.trigger.element, menu.content.element, menu.identifier, placement)
	}
	return menu
}

// Variant sets how the focused item is marked.
func (menu *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(menu.element, KeyVariant, string(variant))
	return menu
}

// Size sets the menu's size.
func (menu *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(menu.element, KeySize, string(size))
	return menu
}

// Palette sets the colours of the solid variant and the focus ring.
func (menu *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(menu.element, palette)
	return menu
}

// Element returns the menu's element.
func (menu *RootComponent) Element() *HtmlElement { return menu.element }

// Component returns the menu for utility styles.
func (menu *RootComponent) Component() *Comp { return &Comp{El: menu.element} }
