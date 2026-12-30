package toggle_tip

// RootComponent is a toggle tip: its button and its tip.
type RootComponent struct {
	element    *HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
	arrow      bool
}

// Root renders a toggle tip. identifier is the id of the tip and must be
// unique on the page. parts are the trigger and the content; the tip
// shows below the button.
func Root(identifier string, parts ...IsComponent) *RootComponent {
	toggleTip := &RootComponent{element: Span().Element(), identifier: identifier}
	recipe.Part(toggleTip.element, RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *TriggerComponent:
			toggleTip.trigger = part
		case *ContentComponent:
			toggleTip.content = part
		}
		toggleTip.element.Children(part.Element())
	}
	if toggleTip.trigger != nil && toggleTip.content != nil {
		toggleTip.content.element.Id(identifier)
		toggleTip.trigger.element.AddAttribute("popovertarget", identifier)
		toggleTip.trigger.element.Aria("controls", identifier)
	}
	return toggleTip.Placement(PlacementBottom)
}

// Placement sets where the tip sits next to the button. It moves to the
// opposite side when there is no room.
func (toggleTip *RootComponent) Placement(placement Placement) *RootComponent {
	if toggleTip.trigger != nil && toggleTip.content != nil {
		positioner := toggleTip.content.element
		positioner.RemoveAttribute("data-style-default")
		positioner.RemoveAttribute("data-classname")
		Anchor(toggleTip.trigger.element, positioner, toggleTip.identifier+"-trigger", placement)
	}
	return toggleTip
}

// Size sets how large the button and the tip's text are.
func (toggleTip *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(toggleTip.element, KeySize, string(size))
	return toggleTip
}

// Palette sets the colour of the button's focus ring.
func (toggleTip *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(toggleTip.element, palette)
	return toggleTip
}

// ShowArrow points the tip at the button with an arrow.
func (toggleTip *RootComponent) ShowArrow() *RootComponent {
	if !toggleTip.arrow && toggleTip.content != nil {
		toggleTip.arrow = true
		panel := toggleTip.content.panel.GetNode()
		panel.InsertBefore(PopoverArrow().Element().GetNode(), panel.FirstChild)
	}
	return toggleTip
}

// Element returns the toggle tip's element.
func (toggleTip *RootComponent) Element() *HtmlElement { return toggleTip.element }

// Component returns the toggle tip for utility styles.
func (toggleTip *RootComponent) Component() *Comp { return &Comp{El: toggleTip.element} }
