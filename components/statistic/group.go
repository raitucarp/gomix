package statistic

// GroupComponent is a row of statistics that wraps on narrow screens.
type GroupComponent struct {
	element *HtmlElement
}

// Group renders statistics side by side.
func Group(statistics ...*RootComponent) *GroupComponent {
	group := &GroupComponent{element: Div().Element()}
	groupRecipe.Part(group.element, RootPart)
	group.element.Role("group")
	for _, statistic := range statistics {
		group.element.Children(statistic.element)
	}
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *Comp { return &Comp{El: group.element} }
