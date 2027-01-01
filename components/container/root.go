package container

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a container.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders children in a centred column of capped width.
func Root(children ...components.IsComponent) *RootComponent {
	container := &RootComponent{element: element.Div().Element()}
	recipe.Part(container.element, ui.RootPart)
	for _, child := range children {
		container.element.Children(child.Element())
	}
	return container
}

// Size sets the widest the container gets.
func (container *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(container.element, ui.KeySize, string(size))
	return container
}

// Fluid lets the container fill the width, keeping its side padding.
func (container *RootComponent) Fluid() *RootComponent {
	recipe.Set(container.element, keyFluid, "true")
	return container
}

// CenterContent centres the children horizontally, each as wide as its
// content.
func (container *RootComponent) CenterContent() *RootComponent {
	recipe.Set(container.element, keyCenterContent, "true")
	return container
}

// Element returns the container's element.
func (container *RootComponent) Element() *element.HtmlElement { return container.element }

// Component returns the container for utility styles.
func (container *RootComponent) Component() *components.Comp {
	return &components.Comp{El: container.element}
}
