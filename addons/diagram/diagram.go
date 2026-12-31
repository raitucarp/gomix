package diagram

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DiagramComponent is a diagram Mermaid draws: a <pre> whose text is the
// diagram's Mermaid source.
type DiagramComponent struct {
	element *element.HtmlElement
}

// Diagram draws Mermaid source as it is: a sequence diagram, a class
// diagram, a timeline or any other kind Mermaid knows. Keep the source in
// a file and embed it, rather than writing it in a Go string.
func Diagram(source string) *DiagramComponent {
	holder := element.Pre(element.Text(source)).Element()
	holder.AddAttribute(diagramAttribute, mermaidLanguage)
	return &DiagramComponent{element: holder}
}

// Label describes the diagram for screen readers.
func (diagram *DiagramComponent) Label(text string) *DiagramComponent {
	diagram.element.AddAttribute("role", "img")
	diagram.element.Aria("label", text)
	return diagram
}

// Element returns the diagram's element.
func (diagram *DiagramComponent) Element() *element.HtmlElement { return diagram.element }

// Component returns the diagram as a component, to style it.
func (diagram *DiagramComponent) Component() *components.Comp {
	return &components.Comp{El: diagram.element}
}
