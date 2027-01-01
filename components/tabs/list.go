package tabs

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ListComponent is the tab list: the row, or column, of tabs.
type ListComponent struct {
	element  *element.HtmlElement
	triggers []*TriggerComponent
}

// List renders the tab list. It is one stop in the Tab order; the arrow
// keys, Home and End move between its tabs.
func List(triggers ...*TriggerComponent) *ListComponent {
	element := element.Div().Element()
	recipe.Part(element, partList)
	element.Role("tablist")
	element.Aria("orientation", string(ui.OrientationHorizontal))
	behavior.RovingFocus(element, behavior.RovingOptions{Orientation: ui.OrientationHorizontal, NoTypeahead: true})
	for _, trigger := range triggers {
		element.Children(trigger.element)
	}
	return &ListComponent{element: element, triggers: triggers}
}

// Indicator adds a highlight that slides to the selected tab when the
// selection changes. It suits the plain variant best. It needs the
// browser behaviour, so it is invisible until the page's script runs.
func (list *ListComponent) Indicator() *ListComponent {
	indicator := element.Span().Element()
	recipe.Part(indicator, partIndicator)
	indicator.Aria("hidden", "true")
	list.element.Children(indicator)
	return list
}

// Element returns the list's element.
func (list *ListComponent) Element() *element.HtmlElement { return list.element }
