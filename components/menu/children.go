package menu

// appendChildren adds the elements of components to element.
func appendChildren(element *HtmlElement, components []IsComponent) {
	for _, component := range components {
		element.Children(component.Element())
	}
}

// anchor places positioner next to trigger at placement, replacing the
// placement it had. The positioner carries no styles of its own (the
// panel does), so its anchor styles can be rewritten.
func anchor(trigger *HtmlElement, positioner *HtmlElement, identifier string, placement Placement) {
	positioner.RemoveAttribute("data-style-default")
	positioner.RemoveAttribute("data-classname")
	Anchor(trigger, positioner, identifier+"-trigger", placement)
}
