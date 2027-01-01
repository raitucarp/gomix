package clipboard

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/element"
)

// IndicatorComponent shows whether the clipboard has just copied.
type IndicatorComponent struct {
	element     *element.HtmlElement
	copyState   *element.HtmlElement
	copiedState *element.HtmlElement
}

// Indicator renders children, a copy icon by default, that change to a
// check mark for a moment after each copy.
func Indicator(children ...components.IsComponent) *IndicatorComponent {
	copyState := element.Span().Element()
	copyState.AddAttributeBool("data-copy-content")
	copiedState := element.Span().Element()
	copiedState.AddAttributeBool("data-copied-content")

	element := element.Span(copyState, copiedState).Element()
	recipe.Part(element, partIndicator)
	indicator := &IndicatorComponent{element: element, copyState: copyState, copiedState: copiedState}
	if len(children) == 0 {
		children = []components.IsComponent{glyph.Render(glyph.Copy)}
	}
	indicator.fill(copyState, children)
	indicator.fill(copiedState, []components.IsComponent{glyph.Render(glyph.Check)})
	return indicator
}

// Copied sets what the indicator shows after a copy, such as the word
// "Copied".
func (indicator *IndicatorComponent) Copied(children ...components.IsComponent) *IndicatorComponent {
	indicator.fill(indicator.copiedState, children)
	return indicator
}

// fill replaces the children of one of the indicator's states.
func (indicator *IndicatorComponent) fill(state *element.HtmlElement, children []components.IsComponent) {
	node := state.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	for _, child := range children {
		state.Children(child.Element())
	}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *element.HtmlElement { return indicator.element }
