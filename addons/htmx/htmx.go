package htmx

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// htmx writes htmx attributes on one element. Each method writes one
// attribute; the swap, request and trigger methods rewrite theirs with
// every call, so their options add up.
type htmx struct {
	element  *element.HtmlElement
	swap     swapSpecification
	request  requestConfiguration
	sync     synchronization
	triggers []string
	// extensions are those hx-ext turns on.
	extensions []Extension
}

// Htmx returns a builder for the htmx attributes of a component's element.
func Htmx(component components.IsComponent) *htmx {
	return &htmx{element: component.Element()}
}

// Element is the element the builder writes to.
func (builder *htmx) Element() *element.HtmlElement { return builder.element }

// Render renders the element.
func (builder *htmx) Render() string { return builder.element.Render() }

// attribute writes one attribute and returns the builder, for chaining.
func (builder *htmx) attribute(name string, value string) *htmx {
	builder.element.AddAttribute(name, value)
	return builder
}
