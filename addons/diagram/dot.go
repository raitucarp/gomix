package diagram

import (
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DotComponent is a graph Graphviz lays out and draws: a <pre> whose text
// is the graph's DOT source.
type DotComponent struct {
	element *element.HtmlElement
}

// Dot draws a graph written in Graphviz's DOT language, as it is, laid out
// by the dot engine unless Engine says otherwise. Keep the source in a
// file and embed it, rather than writing it in a Go string.
func Dot(source string) *DotComponent {
	holder := element.Pre(element.Text(source)).Element()
	holder.AddAttribute(diagramAttribute, dotLanguage)
	return &DotComponent{element: holder}
}

// Engine chooses the Graphviz program that lays the graph out.
func (dot *DotComponent) Engine(engine Engine) *DotComponent {
	dot.element.AddAttribute(engineAttribute, string(engine))
	return dot
}

// Themed colours the graph with the theme's tokens, so it follows light
// and dark mode, in place of the colours its source sets.
func (dot *DotComponent) Themed() *DotComponent {
	dot.element.AddAttributeBool(themedAttribute)
	return dot
}

// Label describes the graph for screen readers.
func (dot *DotComponent) Label(text string) *DotComponent {
	dot.element.AddAttribute("role", "img")
	dot.element.Aria("label", text)
	return dot
}

// Element returns the graph's element.
func (dot *DotComponent) Element() *element.HtmlElement { return dot.element }

// Component returns the graph as a component, to style it.
func (dot *DotComponent) Component() *components.Comp {
	return &components.Comp{El: dot.element}
}

// dotQuoted writes an id or a label as a DOT string, with its quotes and
// backslashes escaped and its line breaks kept.
func dotQuoted(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(text) + `"`
}
