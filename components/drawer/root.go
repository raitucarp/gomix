package drawer

// RootComponent is a drawer: its triggers and its content.
type RootComponent struct {
	element    *HtmlElement
	identifier string
	content    *ContentComponent
	modal      ModalOptions
	dock       Dock
	backdrop   bool
}

// Root renders a drawer. identifier is the id of its drawer element, and
// names its title and description; it must be unique on the page. parts
// are the triggers, the backdrop and the content, which must be among
// them.
func Root(identifier string, parts ...IsComponent) *RootComponent {
	drawer := &RootComponent{element: Div().Element(), identifier: identifier}
	recipe.Part(drawer.element, RootPart)
	backdrop := false
	for _, part := range parts {
		switch part := part.(type) {
		case *ContentComponent:
			drawer.content = part
		case *BackdropComponent:
			backdrop = true
			drawer.backdrop = true
			continue
		}
		drawer.element.Children(part.Element())
	}
	if drawer.content != nil {
		if backdrop {
			drawer.content.element.AddAttributeBool("data-backdrop")
		}
		drawer.applyModal()
	}
	drawer.wire()
	return drawer
}

// wire connects the parts: triggers open the dialog element, close and
// action triggers close it, and the title and description label it.
func (drawer *RootComponent) wire() {
	titled, described := false, false
	open, close := drawer.commands()
	EachPart(drawer.element, recipe.Name(), func(part WiredPart) {
		switch part.Name {
		case partTrigger:
			part.Invoke(drawer.identifier, open)
			if drawer.dock == "" {
				part.SetAttribute("aria-haspopup", "drawer")
			}
			part.SetAttribute("aria-controls", drawer.identifier)
		case partCloseTrigger, partActionTrigger:
			part.Invoke(drawer.identifier, close)
		case partTitle:
			if part.Index == 0 {
				part.SetAttribute("id", drawer.identifier+"-title")
				titled = true
			}
		case partDescription:
			if part.Index == 0 {
				part.SetAttribute("id", drawer.identifier+"-description")
				described = true
			}
		}
	})
	EachPart(drawer.element, recipe.Name(), func(part WiredPart) {
		if part.Name != partPositioner || part.Index > 0 {
			return
		}
		part.SetAttribute("id", drawer.identifier)
		// A docked drawer's popover is no window, so nothing names it.
		if drawer.dock != "" {
			return
		}
		if titled {
			part.SetAttribute("aria-labelledby", drawer.identifier+"-title")
		}
		if described {
			part.SetAttribute("aria-describedby", drawer.identifier+"-description")
		}
	})
}

// applyModal gives the dialog element the modal behaviour with the
// current options.
func (drawer *RootComponent) applyModal() {
	if drawer.content != nil && drawer.dock == "" {
		Modal(drawer.content.element, drawer.modal)
	}
}

// Size sets how wide the drawer is.
func (drawer *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(drawer.element, KeySize, string(size))
	return drawer
}

// Placement sets the edge the drawer slides in from.
func (drawer *RootComponent) Placement(placement Placement) *RootComponent {
	recipe.Set(drawer.element, keyPlacement, string(placement))
	return drawer
}

// Palette sets the colours of the solid action and the focus rings.
func (drawer *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(drawer.element, palette)
	return drawer
}

// PreventLightDismiss keeps the drawer open when the user clicks the
// backdrop; Escape and the drawer's own buttons still close it.
func (drawer *RootComponent) PreventLightDismiss() *RootComponent {
	drawer.modal.NoLightDismiss = true
	drawer.applyModal()
	return drawer
}

// DefaultOpen opens the drawer as soon as the page loads.
func (drawer *RootComponent) DefaultOpen() *RootComponent {
	drawer.modal.DefaultOpen = true
	drawer.applyModal()
	return drawer
}

// Element returns the drawer's element.
func (drawer *RootComponent) Element() *HtmlElement { return drawer.element }

// Component returns the drawer for utility styles.
func (drawer *RootComponent) Component() *Comp { return &Comp{El: drawer.element} }
