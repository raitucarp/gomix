package state

import (
	"fmt"

	"github.com/raitucarp/gomix/components"
	"golang.org/x/net/html"
)

// requireElement stops with a clear message when component is not one
// element: a fragment, which If, Each and the others make, has no
// attributes of its own to carry an id or the hidden attribute.
func requireElement(component components.IsComponent, what string) {
	node := component.Element().GetNode()
	if node.Type != html.ElementNode || node.Data == fragmentTag {
		panic(fmt.Sprintf("gomix: %s must be one element; wrap it in one, such as Box", what))
	}
}

// fragmentTag is the tag of element.Fragment, which rendering replaces
// with its children.
const fragmentTag = "fragment"
