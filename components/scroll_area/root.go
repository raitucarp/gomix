package scroll_area

// RootComponent is a scroll area.
type RootComponent struct {
	element *HtmlElement
	content *HtmlElement
}

// Root renders children in a region that scrolls vertically when they do
// not fit. Give it a height or a maximum height.
func Root(children ...IsComponent) *RootComponent {
	content := Div().Element()
	recipe.Part(content, partContent)
	for _, child := range children {
		content.Children(child.Element())
	}
	area := &RootComponent{element: Div(content).Element(), content: content}
	recipe.Part(area.element, RootPart)
	area.element.TabIndex(0) // keyboard users scroll it once focused
	return area
}

// Variant sets when the scrollbar shows.
func (area *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(area.element, KeyVariant, string(variant))
	return area
}

// Size sets the width of the scrollbar.
func (area *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(area.element, KeySize, string(size))
	return area
}

// Axis sets the direction the area scrolls in.
func (area *RootComponent) Axis(axis Axis) *RootComponent {
	recipe.Set(area.element, keyAxis, string(axis))
	return area
}

// Height fixes the area's height, in spacing units.
func (area *RootComponent) Height(units int) *RootComponent {
	area.element.Style(H(units))
	return area
}

// MaxHeight lets the area grow with its content up to a height, in
// spacing units, and scroll beyond it.
func (area *RootComponent) MaxHeight(units int) *RootComponent {
	area.element.Style(MaxH(units))
	return area
}

// Label names the area, which makes it a region landmark that screen
// reader users can find and know what they are scrolling.
func (area *RootComponent) Label(label string) *RootComponent {
	area.element.Role("region")
	area.element.Aria("label", label)
	return area
}

// ContainOverscroll keeps scrolling past the end of the area from
// scrolling the page behind it.
func (area *RootComponent) ContainOverscroll() *RootComponent {
	area.element.Style(OverscrollContain())
	return area
}

// Element returns the scroll area's element.
func (area *RootComponent) Element() *HtmlElement { return area.element }

// Component returns the scroll area for utility styles.
func (area *RootComponent) Component() *Comp { return &Comp{El: area.element} }
