package clipboard

// IndicatorComponent shows whether the clipboard has just copied.
type IndicatorComponent struct {
	element     *HtmlElement
	copyState   *HtmlElement
	copiedState *HtmlElement
}

// Indicator renders children, a copy icon by default, that change to a
// check mark for a moment after each copy.
func Indicator(children ...IsComponent) *IndicatorComponent {
	copyState := Span().Element()
	copyState.AddAttributeBool("data-copy-content")
	copiedState := Span().Element()
	copiedState.AddAttributeBool("data-copied-content")

	element := Span(copyState, copiedState).Element()
	recipe.Part(element, partIndicator)
	indicator := &IndicatorComponent{element: element, copyState: copyState, copiedState: copiedState}
	if len(children) == 0 {
		children = []IsComponent{GlyphRender(Copy)}
	}
	indicator.fill(copyState, children)
	indicator.fill(copiedState, []IsComponent{GlyphRender(Check)})
	return indicator
}

// Copied sets what the indicator shows after a copy, such as the word
// "Copied".
func (indicator *IndicatorComponent) Copied(children ...IsComponent) *IndicatorComponent {
	indicator.fill(indicator.copiedState, children)
	return indicator
}

// fill replaces the children of one of the indicator's states.
func (indicator *IndicatorComponent) fill(state *HtmlElement, children []IsComponent) {
	node := state.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	for _, child := range children {
		state.Children(child.Element())
	}
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *HtmlElement { return indicator.element }
