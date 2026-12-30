package code

// RootComponent is a piece of code within text.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a code element holding children, usually one text node.
func Root(children ...IsComponent) *RootComponent {
	element := Span().Element()
	element.ChangeTagName("code")
	recipe.Part(element, RootPart)
	SetPalette(element, defaultPalette)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the chip's look.
func (code *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(code.element, KeyVariant, string(variant))
	return code
}

// Size sets the chip's size.
func (code *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(code.element, KeySize, string(size))
	return code
}

// Palette sets the chip's colours.
func (code *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(code.element, palette)
	return code
}

// Element returns the code element.
func (code *RootComponent) Element() *HtmlElement { return code.element }

// Component returns the code for utility styles.
func (code *RootComponent) Component() *Comp { return &Comp{El: code.element} }
