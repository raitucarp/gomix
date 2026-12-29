package steps

import "strconv"

// ContentComponent is the panel of one step.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders the panel shown while the step at index is current,
// counting from zero.
func Content(index int, children ...IsComponent) *ContentComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("data-index", strconv.Itoa(index))
	AttachBinding(element, contentBinding)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the panel's element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
