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
	// inherited is whether the attributes written from now on apply to
	// the element's descendants too.
	inherited bool
}

// Htmx returns a builder for the htmx attributes of a component's element.
func Htmx(component components.IsComponent) *htmx {
	return &htmx{element: component.Element()}
}

// Element is the element the builder writes to.
func (builder *htmx) Element() *element.HtmlElement { return builder.element }

// Render renders the element.
func (builder *htmx) Render() string { return builder.element.Render() }

// attribute writes one attribute, in place of the one of the same name,
// inherited or not, and returns the builder, for chaining.
func (builder *htmx) attribute(name string, value string) *htmx {
	builder.element.RemoveAttribute(name)
	builder.element.RemoveAttribute(name + inheritedSuffix)
	if builder.inherited && inheritable[name] {
		name += inheritedSuffix
	}
	builder.element.AddAttribute(name, value)
	return builder
}

// flag writes one attribute without a value and returns the builder.
func (builder *htmx) flag(name string) *htmx {
	builder.element.AddAttributeBool(name)
	return builder
}
