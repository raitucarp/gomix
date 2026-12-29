package group

// RootComponent is a group.
type RootComponent struct {
	element *HtmlElement
	items   []*HtmlElement
}

// Root renders children side by side as a group.
func Root(children ...IsComponent) *RootComponent {
	group := &RootComponent{element: Div().Element()}
	recipe.Part(group.element, RootPart)
	group.element.Role("group")
	for index, child := range children {
		item := child.Element()
		addClass(item, recipe.ClassOf(partItem))
		item.AddAttribute("data-"+string(keyItemPosition), position(index, len(children)))
		item.AddAttribute("data-"+string(keyItemOrientation), string(OrientationHorizontal))
		group.element.Children(item)
		group.items = append(group.items, item)
	}
	return group
}

// position names where the child at index sits among count children.
func position(index int, count int) string {
	switch {
	case count == 1:
		return positionOnly
	case index == 0:
		return positionFirst
	case index == count-1:
		return positionLast
	default:
		return positionMiddle
	}
}

// Attached joins the children into one block: no gap, shared borders, and
// rounded corners only at the ends.
func (group *RootComponent) Attached() *RootComponent {
	recipe.Set(group.element, keyAttached, "true")
	group.markItems(keyItemAttached, "true")
	return group
}

// Grow makes the group fill its row and each child an equal share of it.
func (group *RootComponent) Grow() *RootComponent {
	recipe.Set(group.element, keyGrow, "true")
	group.markItems(keyItemGrow, "true")
	return group
}

// Orientation lays the children out side by side (the default) or
// stacked.
func (group *RootComponent) Orientation(orientation Orientation) *RootComponent {
	recipe.Set(group.element, KeyOrientation, string(orientation))
	group.element.Aria("orientation", string(orientation))
	group.markItems(keyItemOrientation, string(orientation))
	return group
}

// Label names the group for assistive technology, as in "Text alignment".
func (group *RootComponent) Label(label string) *RootComponent {
	group.element.Aria("label", label)
	return group
}

// markItems sets a variant attribute on every child.
func (group *RootComponent) markItems(key VariantKey, value string) {
	for _, item := range group.items {
		item.AddAttribute("data-"+string(key), value)
	}
}

// Element returns the group's element.
func (group *RootComponent) Element() *HtmlElement { return group.element }

// Component returns the group for utility styles.
func (group *RootComponent) Component() *Comp { return &Comp{El: group.element} }
