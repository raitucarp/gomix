package aspect_ratio

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// RootComponent is an aspect ratio frame.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a 4:3 frame that its child fills.
func Root(children ...components.IsComponent) *RootComponent {
	frame := &RootComponent{element: element.Div().Element()}
	recipe.Part(frame.element, ui.RootPart)
	for _, child := range children {
		frame.element.Children(child.Element())
	}
	return frame
}

// Ratio sets the frame's width divided by its height, as in Ratio(16.0/9)
// or the shortcuts RatioWide() and RatioSquare().
func (frame *RootComponent) Ratio(ratio Ratio) *RootComponent {
	frame.element.Style(styles.Aspect(value.Number(float64(ratio))))
	return frame
}

// Element returns the frame's element.
func (frame *RootComponent) Element() *element.HtmlElement { return frame.element }

// Component returns the frame for utility styles.
func (frame *RootComponent) Component() *components.Comp { return &components.Comp{El: frame.element} }
