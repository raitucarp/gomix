package statistic

// ValueUnitComponent is the unit after a statistic's value, such as "ms" or
// "kg", set smaller than the value.
type ValueUnitComponent struct {
	element *HtmlElement
}

// ValueUnit renders the unit after a statistic's value. Put it in ValueText.
func ValueUnit(children ...IsComponent) *ValueUnitComponent {
	element := Span().Element()
	recipe.Part(element, partValueUnit)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ValueUnitComponent{element: element}
}

// Element returns the unit's element.
func (unit *ValueUnitComponent) Element() *HtmlElement { return unit.element }
