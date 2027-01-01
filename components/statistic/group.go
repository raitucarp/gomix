package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// GroupComponent is a row of statistics that wraps on narrow screens.
type GroupComponent struct {
	element *element.HtmlElement
}

// Group renders statistics side by side.
func Group(statistics ...*RootComponent) *GroupComponent {
	group := &GroupComponent{element: element.Div().Element()}
	groupRecipe.Part(group.element, ui.RootPart)
	group.element.Role("group")
	for _, statistic := range statistics {
		group.element.Children(statistic.element)
	}
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *element.HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *components.Comp { return &components.Comp{El: group.element} }
