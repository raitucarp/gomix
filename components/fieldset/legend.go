package fieldset

// LegendComponent is the caption of a fieldset.
type LegendComponent struct {
	element *HtmlElement
}

// Legend renders the fieldset's caption, which names the group for
// assistive technology.
func Legend(children ...IsComponent) *LegendComponent {
	element := Div().Element()
	element.ChangeTagName("legend")
	recipe.Part(element, partLegend)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LegendComponent{element: element}
}

// Element returns the legend's element.
func (legend *LegendComponent) Element() *HtmlElement { return legend.element }
