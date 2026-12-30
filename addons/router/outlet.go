package router

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// outletAttribute names an outlet, as router.js reads it.
const outletAttribute = "data-router-outlet"

// OutletComponent is a part of a page that the router swaps when the next
// page fills it with something else.
type OutletComponent struct {
	element *element.HtmlElement
}

// Outlet marks children as a part of the page that changes from page to
// page. name says which frame holds it: two pages whose outlets share a
// name share what is around them, so going between them swaps the outlet
// alone. Outlets nest, and the router swaps the deepest outlet both pages
// share. An outlet takes no box of its own, so it leaves the layout of its
// children as it is.
func Outlet(name string, children ...components.IsComponent) *OutletComponent {
	outlet := element.Div().Element()
	outlet.AddAttribute(outletAttribute, name)
	for _, child := range children {
		outlet.Children(child.Element())
	}
	outlet.Style(styles.Contents())
	return &OutletComponent{element: outlet}
}

// Element returns the outlet's element.
func (outlet *OutletComponent) Element() *element.HtmlElement { return outlet.element }

// Component returns the outlet as a component.
func (outlet *OutletComponent) Component() *components.Comp {
	return &components.Comp{El: outlet.element}
}
