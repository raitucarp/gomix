package action_bar

import "encoding/json"

// RootComponent is an action bar: a popover element holding the bar.
type RootComponent struct {
	element    *HtmlElement
	positioner *HtmlElement
	panel      *HtmlElement
	options    actionBarOptions
}

// Root renders an action bar of children, hidden until it opens.
// identifier is the bar's id and must be unique on the page; children are
// the bar's selection, separators, buttons and close trigger.
func Root(identifier string, children ...IsComponent) *RootComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	for _, child := range children {
		panel.Children(child.Element())
	}
	positioner := Div(panel).Element()
	recipe.Part(positioner, partPositioner)
	positioner.Id(identifier)
	positioner.AddAttribute("popover", "manual")
	positioner.Role("toolbar")
	positioner.AriaTranslation("label", Messages.Actions())
	element := Div(positioner).Element()
	recipe.Part(element, RootPart)
	bar := &RootComponent{element: element, positioner: positioner, panel: panel}
	bar.applyOptions()
	return bar
}

// applyOptions writes the behaviour options into x-data.
func (bar *RootComponent) applyOptions() {
	encoded, _ := json.Marshal(bar.options)
	bar.positioner.AddAttribute("x-data", actionBarData+"("+string(encoded)+")")
}

// Selection makes the bar follow the checkboxes named name: it shows
// while any is checked and its close trigger unchecks them.
func (bar *RootComponent) Selection(name string) *RootComponent {
	bar.options.Selection = name
	bar.applyOptions()
	return bar
}

// DefaultOpen shows the bar when the page loads, for a bar that follows
// no selection.
func (bar *RootComponent) DefaultOpen() *RootComponent {
	bar.options.Open = true
	bar.applyOptions()
	return bar
}

// Label names the bar for assistive technology. It is "Actions" unless
// set.
func (bar *RootComponent) Label(label string) *RootComponent {
	bar.positioner.Aria("label", label)
	return bar
}

// Placement sets where along the bottom of the page the bar sits.
func (bar *RootComponent) Placement(placement Placement) *RootComponent {
	recipe.Set(bar.element, keyPlacement, string(placement))
	return bar
}

// Palette sets the colours of the focus ring.
func (bar *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(bar.element, palette)
	return bar
}

// Element returns the action bar's element.
func (bar *RootComponent) Element() *HtmlElement { return bar.element }

// Component returns the bar for utility styles.
func (bar *RootComponent) Component() *Comp { return &Comp{El: bar.panel} }
