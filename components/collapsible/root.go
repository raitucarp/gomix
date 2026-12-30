package collapsible

// RootComponent is a collapsible: a details element holding its trigger
// and its content.
type RootComponent struct {
	element *HtmlElement
	trigger *TriggerComponent
}

// Root renders a collapsible, closed until it is opened.
func Root(trigger *TriggerComponent, content *ContentComponent) *RootComponent {
	element := Details(trigger.element, content.element).Element()
	recipe.Part(element, RootPart)
	return &RootComponent{element: element, trigger: trigger}
}

// DefaultOpen opens the collapsible when the page loads.
func (collapsible *RootComponent) DefaultOpen() *RootComponent {
	collapsible.element.AddAttributeBool("open")
	return collapsible
}

// Disabled keeps the collapsible from being opened or closed: its trigger
// is dimmed, ignores the pointer and leaves the focus order.
func (collapsible *RootComponent) Disabled() *RootComponent {
	collapsible.element.AddAttributeBool("data-disabled")
	trigger := collapsible.trigger.element
	trigger.Aria("disabled", "true")
	trigger.AddAttribute("tabindex", "-1")
	return collapsible
}

// CollapsedHeight keeps the top of the content visible, up to height, while
// the collapsible is closed, as in a "show more" section. Browsers without
// the details-content pseudo-element hide the content entirely instead.
func (collapsible *RootComponent) CollapsedHeight(height Value) *RootComponent {
	collapsible.element.AddAttributeBool("data-has-collapsed-size")
	collapsible.element.Style(
		Not(SelectorParam("[open]"), DetailsContent(CSSProperty("content-visibility", "visible"), HValueBy(height))),
	)
	return collapsible
}

// Palette sets the colour of the trigger's focus ring.
func (collapsible *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(collapsible.element, palette)
	return collapsible
}

// Element returns the collapsible's element.
func (collapsible *RootComponent) Element() *HtmlElement { return collapsible.element }

// Component returns the collapsible for utility styles.
func (collapsible *RootComponent) Component() *Comp { return &Comp{El: collapsible.element} }
