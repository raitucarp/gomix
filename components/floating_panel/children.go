package floating_panel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// appendChildren adds the elements of components to element.
func appendChildren(element *element.HtmlElement, components []components.IsComponent) {
	for _, component := range components {
		element.Children(component.Element())
	}
}
