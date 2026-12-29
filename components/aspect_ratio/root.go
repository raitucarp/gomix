package aspect_ratio

// RootComponent is an aspect ratio frame.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a 4:3 frame that its child fills.
func Root(children ...IsComponent) *RootComponent {
	frame := &RootComponent{element: Div().Element()}
	recipe.Part(frame.element, RootPart)
	for _, child := range children {
		frame.element.Children(child.Element())
	}
	return frame
}

// Ratio sets the frame's width divided by its height, as in Ratio(16.0/9)
// or the shortcuts RatioWide() and RatioSquare().
func (frame *RootComponent) Ratio(ratio Ratio) *RootComponent {
	frame.element.Style(Aspect(Number(float64(ratio))))
	return frame
}

// Element returns the frame's element.
func (frame *RootComponent) Element() *HtmlElement { return frame.element }

// Component returns the frame for utility styles.
func (frame *RootComponent) Component() *Comp { return &Comp{El: frame.element} }
