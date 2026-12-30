package router

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Navigation writes what the router reads on one element: whether it is
// an outlet, whether a link follows the page on show, and when its page
// is fetched ahead of the click.
type Navigation struct {
	element *element.HtmlElement
}

// Router marks how the router treats a component's element.
func Router(component components.IsComponent) *Navigation {
	return &Navigation{element: component.Element()}
}

// Element returns the marked element.
func (navigation *Navigation) Element() *element.HtmlElement { return navigation.element }

// Component returns the marked element as a component.
func (navigation *Navigation) Component() *components.Comp {
	return &components.Comp{El: navigation.element}
}

// Render renders the marked element.
func (navigation *Navigation) Render() string { return navigation.element.Render() }

// set writes one attribute and returns the builder, for chaining.
func (navigation *Navigation) set(attribute, value string) *Navigation {
	navigation.element.AddAttribute(attribute, value)
	return navigation
}
