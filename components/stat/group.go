package stat

// GroupComponent is a row of stats that wraps on narrow screens.
type GroupComponent struct {
	element *HtmlElement
}

// Group renders stats side by side.
func Group(stats ...*RootComponent) *GroupComponent {
	group := &GroupComponent{element: Div().Element()}
	groupRecipe.Part(group.element, RootPart)
	group.element.Role("group")
	for _, stat := range stats {
		group.element.Children(stat.element)
	}
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *Comp { return &Comp{El: group.element} }
