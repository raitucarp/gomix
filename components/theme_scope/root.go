package themescope

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a part of the page with its own palette or colour
// scheme.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders children in a scope. Without options it only paints the
// page background and text colour; ColorScheme and Palette change them.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Div().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// ColorScheme forces the subtree into light or dark mode.
func (scope *RootComponent) ColorScheme(scheme ColorScheme) *RootComponent {
	recipe.Set(scope.element, keyColorScheme, string(scheme))
	return scope
}

// Palette sets the palette of the whole subtree.
func (scope *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(scope.element, palette)
	return scope
}

// Transparent leaves the background to what is behind the scope, so
// only text and components take the scheme.
func (scope *RootComponent) Transparent() *RootComponent {
	recipe.Set(scope.element, keyTransparent, "true")
	return scope
}

// Element returns the scope's element.
func (scope *RootComponent) Element() *element.HtmlElement { return scope.element }

// Component returns the scope for utility styles.
func (scope *RootComponent) Component() *components.Comp { return &components.Comp{El: scope.element} }
