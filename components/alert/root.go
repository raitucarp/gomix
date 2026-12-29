package alert

// RootComponent is an alert.
type RootComponent struct {
	element       *HtmlElement
	indicator     *HtmlElement
	status        Status
	paletteChosen bool
	iconChosen    bool
}

// Root renders an info alert: the status glyph, then children, usually a
// Title and a Description.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)

	indicator := Span().Element()
	recipe.Part(indicator, partIndicator)
	content := Div().Element()
	recipe.Part(content, partContent)
	for _, child := range children {
		content.Children(child.Element())
	}
	element.Children(indicator, content)

	alert := &RootComponent{element: element, indicator: indicator}
	return alert.Status(StatusInfo)
}

// Status sets what the alert reports: its glyph, palette and role.
func (alert *RootComponent) Status(status Status) *RootComponent {
	look, known := statusLooks[status]
	if !known {
		status, look = StatusInfo, statusLooks[StatusInfo]
	}
	alert.status = status
	alert.element.AddAttribute("data-status", string(status))
	alert.element.Role(look.role)
	if !alert.paletteChosen {
		SetPalette(alert.element, look.palette)
	}
	if !alert.iconChosen {
		alert.setIcon(RenderGlyph(look.glyph))
	}
	return alert
}

// Icon replaces the status glyph with icon, such as another glyph, an
// icon of an icon module, or a Spinner for work in progress.
func (alert *RootComponent) Icon(icon IsComponent) *RootComponent {
	alert.iconChosen = true
	alert.setIcon(icon.Element())
	return alert
}

func (alert *RootComponent) setIcon(icon *HtmlElement) {
	node := alert.indicator.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	icon.Aria("hidden", "true")
	alert.indicator.Children(icon)
}

// Variant sets the alert's look.
func (alert *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(alert.element, KeyVariant, string(variant))
	return alert
}

// Size sets the alert's size.
func (alert *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(alert.element, KeySize, string(size))
	return alert
}

// Palette overrides the colours the status chose.
func (alert *RootComponent) Palette(palette Palette) *RootComponent {
	alert.paletteChosen = true
	SetPalette(alert.element, palette)
	return alert
}

// Element returns the alert's element.
func (alert *RootComponent) Element() *HtmlElement { return alert.element }

// Component returns the alert for utility styles.
func (alert *RootComponent) Component() *Comp { return &Comp{El: alert.element} }
