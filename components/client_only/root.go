package clientonly

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is content shown once Alpine starts.
type RootComponent struct {
	children []components.IsComponent
	fallback []components.IsComponent
}

// Root shows children once Alpine starts.
func Root(children ...components.IsComponent) *RootComponent {
	return &RootComponent{children: children}
}

// Fallback shows children until Alpine starts, and for good without
// JavaScript.
func (clientOnly *RootComponent) Fallback(children ...components.IsComponent) *RootComponent {
	clientOnly.fallback = children
	return clientOnly
}

// Element returns the block: the cloaked content, then the fallback.
func (clientOnly *RootComponent) Element() *element.HtmlElement {
	content := element.Div().Element()
	recipe.Part(content, partContent)
	alpinejs.Alpine(content).Cloak()
	for _, child := range clientOnly.children {
		content.Children(child.Element())
	}

	fallback := element.Div().Element()
	recipe.Part(fallback, partFallback)
	for _, child := range clientOnly.fallback {
		fallback.Children(child.Element())
	}

	root := element.Div(content, fallback).Element()
	recipe.Part(root, ui.RootPart)
	alpinejs.Alpine(root).Data(map[string]any{})
	return root
}

// Component returns the block for utility styles.
func (clientOnly *RootComponent) Component() *components.Comp {
	return &components.Comp{El: clientOnly.Element()}
}
