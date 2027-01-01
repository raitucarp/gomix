package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// The parts of a hero, each a class and data-part on its element.
const (
	partContent     = "content"
	partEyebrow     = "eyebrow"
	partTitle       = "title"
	partDescription = "description"
	partActions     = "actions"
	partMedia       = "media"
)

// KeyLayout is the variant key of the hero's layout.
const KeyLayout ui.VariantKey = "layout"

// part renders children inside element, marked as part.
func part(theElement *element.HtmlElement, name string, children []components.IsComponent) *element.HtmlElement {
	recipe.Part(theElement, name)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return theElement
}
