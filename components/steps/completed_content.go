package steps

// CompletedContentComponent is the panel shown once every step is done.
type CompletedContentComponent struct {
	element *HtmlElement
}

// CompletedContent renders the panel shown after the last step, such as a
// confirmation.
func CompletedContent(children ...IsComponent) *CompletedContentComponent {
	element := Div().Element()
	recipe.Part(element, partCompletedContent)
	AttachBinding(element, completedContentBinding)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CompletedContentComponent{element: element}
}

// Element returns the panel's element.
func (content *CompletedContentComponent) Element() *HtmlElement { return content.element }
