package design

import "github.com/raitucarp/gomix/element"

// Attribute is the attribute that applies a design system to an element
// and what it holds, as Apply writes it.
const Attribute = "data-design"

// Apply applies the design system to el and everything inside it: its
// colour scales, text styles and settings, its roles and default palette,
// its modes and its components' looks. Pages that hold el get the
// stylesheet that does it.
func (definition *Definition) Apply(el element.IsElement) *element.HtmlElement {
	definition.build()
	applied := el.Element()
	applied.AddAttribute(Attribute, definition.Slug())
	return applied
}

// scope selects the elements the design system is applied to.
func (definition *Definition) scope() string {
	return "[" + Attribute + `="` + definition.Slug() + `"]`
}
