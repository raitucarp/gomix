package drawer

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the drawer panel: a dialog element holding the
// header, body and footer, placed on an edge of the viewport.
type ContentComponent struct {
	element *element.HtmlElement
	panel   *element.HtmlElement
}

// Content renders the drawer panel. It shows modally when a trigger is
// pressed.
func Content(children ...components.IsComponent) *ContentComponent {
	panel := element.Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, closeTriggerFirst(children))
	element := element.Dialog(panel).Element()
	recipe.Part(element, partPositioner)
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the dialog element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.panel}
}

// closeTriggerFirst moves the close trigger to the front. It sits in the
// corner wherever it is, and coming first it takes the focus the window
// gives its first control on opening, so a long window opens scrolled to
// its top rather than to its footer.
func closeTriggerFirst(children []components.IsComponent) []components.IsComponent {
	ordered := []components.IsComponent{}
	for _, child := range children {
		if _, isClose := child.(*CloseTriggerComponent); isClose {
			ordered = append(ordered, child)
		}
	}
	for _, child := range children {
		if _, isClose := child.(*CloseTriggerComponent); !isClose {
			ordered = append(ordered, child)
		}
	}
	return ordered
}
