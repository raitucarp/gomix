package tabs

// ListComponent is the tab list: the row, or column, of tabs.
type ListComponent struct {
	element  *HtmlElement
	triggers []*TriggerComponent
}

// List renders the tab list. It is one stop in the Tab order; the arrow
// keys, Home and End move between its tabs.
func List(triggers ...*TriggerComponent) *ListComponent {
	element := Div().Element()
	recipe.Part(element, partList)
	element.Role("tablist")
	element.Aria("orientation", string(OrientationHorizontal))
	RovingFocus(element, RovingOptions{Orientation: OrientationHorizontal, NoTypeahead: true})
	for _, trigger := range triggers {
		element.Children(trigger.element)
	}
	return &ListComponent{element: element, triggers: triggers}
}

// Indicator adds a highlight that slides to the selected tab when the
// selection changes. It suits the plain variant best. It needs the
// browser behaviour, so it is invisible until the page's script runs.
func (list *ListComponent) Indicator() *ListComponent {
	indicator := Span().Element()
	recipe.Part(indicator, partIndicator)
	indicator.Aria("hidden", "true")
	list.element.Children(indicator)
	return list
}

// Element returns the list's element.
func (list *ListComponent) Element() *HtmlElement { return list.element }
