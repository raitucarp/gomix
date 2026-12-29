package toolbar

// GroupComponent is a set of related controls inside a toolbar, such as
// the alignment buttons. The arrow keys move through groups as if they
// were not there.
type GroupComponent struct {
	element    *HtmlElement
	separators []*HtmlElement
}

// Group renders a group of controls.
func Group(children ...IsComponent) *GroupComponent {
	group := &GroupComponent{element: Div().Element()}
	recipe.Part(group.element, partGroup)
	group.element.Role("group")
	for _, child := range children {
		group.element.Children(child.Element())
		group.separators = append(group.separators, separatorsIn(child)...)
	}
	return group
}

// Label names the group for assistive technology, as in "Alignment".
func (group *GroupComponent) Label(label string) *GroupComponent {
	group.element.Aria("label", label)
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *HtmlElement { return group.element }
