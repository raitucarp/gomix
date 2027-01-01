package alert

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is an alert.
type RootComponent struct {
	element       *element.HtmlElement
	indicator     *element.HtmlElement
	status        Status
	paletteChosen bool
	iconChosen    bool
}

// Root renders an info alert: the status glyph, then children, usually a
// Title and a Description.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)

	indicator := element.Span().Element()
	recipe.Part(indicator, partIndicator)
	content := element.Div().Element()
	recipe.Part(content, partContent)
	for _, child := range children {
		content.Children(child.Element())
	}
	theElement.Children(indicator, content)

	alert := &RootComponent{element: theElement, indicator: indicator}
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
		ui.SetPalette(alert.element, look.palette)
	}
	if !alert.iconChosen {
		alert.setIcon(ui.RenderGlyph(look.glyph))
	}
	return alert
}

// Icon replaces the status glyph with icon, such as another glyph, an
// icon of an icon module, or a Spinner for work in progress.
func (alert *RootComponent) Icon(icon components.IsComponent) *RootComponent {
	alert.iconChosen = true
	alert.setIcon(icon.Element())
	return alert
}

func (alert *RootComponent) setIcon(icon *element.HtmlElement) {
	node := alert.indicator.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	icon.Aria("hidden", "true")
	alert.indicator.Children(icon)
}

// Variant sets the alert's look.
func (alert *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(alert.element, ui.KeyVariant, string(variant))
	return alert
}

// Size sets the alert's size.
func (alert *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(alert.element, ui.KeySize, string(size))
	return alert
}

// Palette overrides the colours the status chose.
func (alert *RootComponent) Palette(palette ui.Palette) *RootComponent {
	alert.paletteChosen = true
	ui.SetPalette(alert.element, palette)
	return alert
}

// Element returns the alert's element.
func (alert *RootComponent) Element() *element.HtmlElement { return alert.element }

// Component returns the alert for utility styles.
func (alert *RootComponent) Component() *components.Comp { return &components.Comp{El: alert.element} }
