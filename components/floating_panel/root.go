package floating_panel

import (
	"encoding/json"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a floating panel: its trigger and the panel.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
	options    panelOptions
}

// Root renders a floating panel. identifier is the panel's id and must be
// unique on the page; parts are the trigger and the content. The panel is
// 320 by 256 pixels and opens in the middle of the window unless set.
func Root(identifier string, parts ...components.IsComponent) *RootComponent {
	panel := &RootComponent{
		element:    element.Div().Element(),
		identifier: identifier,
		options:    panelOptions{Width: 320, Height: 256, MinimumWidth: 200, MinimumHeight: 120},
	}
	recipe.Part(panel.element, ui.RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *TriggerComponent:
			panel.trigger = part
		case *ContentComponent:
			panel.content = part
		}
		panel.element.Children(part.Element())
	}
	panel.wire()
	panel.applyOptions()
	return panel
}

// wire links the trigger, close trigger and title to the panel and adds
// the resize triggers.
func (panel *RootComponent) wire() {
	if panel.content == nil {
		return
	}
	positioner := panel.content.element
	positioner.Id(element.ElementIdentifier(panel.identifier))
	for _, axis := range resizeAxes {
		handle := element.Div().Element()
		recipe.Part(handle, partResizeTrigger)
		handle.AddAttribute("data-axis", string(axis))
		handle.AriaHidden(true)
		panel.content.panel.Children(handle)
	}
	behavior.EachPart(panel.element, recipe.Name(), func(part behavior.WiredPart) {
		switch part.Name {
		case partTrigger:
			part.SetAttribute("popovertarget", panel.identifier)
			part.SetAttribute("aria-controls", panel.identifier)
		case partCloseTrigger:
			part.SetAttribute("popovertarget", panel.identifier)
			part.SetAttribute("popovertargetaction", "hide")
		case partTitle:
			part.SetAttribute("id", panel.identifier+"-title")
			positioner.AriaLabelledBy(element.ElementIdentifier(panel.identifier + "-title"))
		}
	})
}

// applyOptions writes the behaviour options into x-data.
func (panel *RootComponent) applyOptions() {
	if panel.content == nil {
		return
	}
	positioner := panel.content.element
	encoded, _ := json.Marshal(panel.options)
	positioner.AddAttribute("x-data", floatingPanelData+"("+string(encoded)+")")
	if panel.options.DisableResize {
		positioner.AddAttributeBool("data-disable-resize")
	} else {
		positioner.RemoveAttribute("data-disable-resize")
	}
}

// DefaultSize sets the panel's width and height in pixels.
func (panel *RootComponent) DefaultSize(width int, height int) *RootComponent {
	panel.options.Width, panel.options.Height = width, height
	panel.applyOptions()
	return panel
}

// DefaultPosition sets where the panel's top-left corner first opens, in
// pixels from the top-left of the window.
func (panel *RootComponent) DefaultPosition(x int, y int) *RootComponent {
	panel.options.X, panel.options.Y = x, y
	panel.applyOptions()
	return panel
}

// MinimumSize sets the smallest width and height resizing allows, in
// pixels. It is 200 by 120 unless set.
func (panel *RootComponent) MinimumSize(width int, height int) *RootComponent {
	panel.options.MinimumWidth, panel.options.MinimumHeight = width, height
	panel.applyOptions()
	return panel
}

// DisableDrag keeps the panel where it opened.
func (panel *RootComponent) DisableDrag() *RootComponent {
	panel.options.DisableDrag = true
	panel.applyOptions()
	return panel
}

// DisableResize keeps the panel at its size and hides its resize
// triggers.
func (panel *RootComponent) DisableResize() *RootComponent {
	panel.options.DisableResize = true
	panel.applyOptions()
	return panel
}

// KeepOnEscape keeps the panel open when Escape is pressed inside it.
func (panel *RootComponent) KeepOnEscape() *RootComponent {
	panel.options.KeepOnEscape = true
	panel.applyOptions()
	return panel
}

// DefaultOpen opens the panel when the page loads.
func (panel *RootComponent) DefaultOpen() *RootComponent {
	panel.options.DefaultOpen = true
	panel.applyOptions()
	return panel
}

// Size sets the panel's text and spacing size.
func (panel *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(panel.element, ui.KeySize, string(size))
	return panel
}

// Palette sets the colours of the focus ring.
func (panel *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(panel.element, palette)
	return panel
}

// Element returns the floating panel's element.
func (panel *RootComponent) Element() *element.HtmlElement { return panel.element }

// Component returns the floating panel for utility styles.
func (panel *RootComponent) Component() *components.Comp { return &components.Comp{El: panel.element} }
