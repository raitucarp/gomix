package drawer

// ContentComponent is the drawer panel: a dialog element holding the
// header, body and footer, placed on an edge of the viewport.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders the drawer panel. It shows modally when a trigger is
// pressed.
func Content(children ...IsComponent) *ContentComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, closeTriggerFirst(children))
	element := Dialog(panel).Element()
	recipe.Part(element, partPositioner)
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the dialog element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }

// closeTriggerFirst moves the close trigger to the front. It sits in the
// corner wherever it is, and coming first it takes the focus the window
// gives its first control on opening, so a long window opens scrolled to
// its top rather than to its footer.
func closeTriggerFirst(children []IsComponent) []IsComponent {
	ordered := []IsComponent{}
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
