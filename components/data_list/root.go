package data_list

// RootComponent is a data list.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a data list of items.
func Root(items ...*ItemComponent) *RootComponent {
	list := &RootComponent{element: Dl().Element()}
	recipe.Part(list.element, RootPart)
	for _, item := range items {
		list.element.Children(item.element)
	}
	return list
}

// Variant sets the data list's look.
func (list *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(list.element, KeyVariant, string(variant))
	return list
}

// Size sets the data list's size.
func (list *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(list.element, KeySize, string(size))
	return list
}

// Orientation stacks each label above its value (vertical, the default)
// or puts it beside the value (horizontal).
func (list *RootComponent) Orientation(orientation Orientation) *RootComponent {
	recipe.Set(list.element, KeyOrientation, string(orientation))
	return list
}

// Divided draws a line between items.
func (list *RootComponent) Divided() *RootComponent {
	recipe.Set(list.element, keyDivided, dividedOn)
	return list
}

// Element returns the data list's element.
func (list *RootComponent) Element() *HtmlElement { return list.element }

// Component returns the data list for utility styles.
func (list *RootComponent) Component() *Comp { return &Comp{El: list.element} }
