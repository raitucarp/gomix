package math

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// FormulaComponent is a TeX formula the addon typesets: a <span> set in
// the line of text, or a <div> on a line of its own.
type FormulaComponent struct {
	element *element.HtmlElement
}

// Formula sets a TeX formula inside a line of text, as in
// Formula(`a^2 + b^2 = c^2`). Write TeX in a raw string, so its
// backslashes need no escaping.
func Formula(tex string) *FormulaComponent {
	formula := element.Span(element.Text(tex)).Element()
	formula.AddAttribute(formulaAttribute, inlineDisplay)
	return &FormulaComponent{element: formula}
}

// Equation sets a TeX formula on a line of its own, centred and larger,
// as in Equation(`\int_0^1 x^2\,dx = \frac{1}{3}`). A long equation
// scrolls sideways rather than overflowing the page.
func Equation(tex string) *FormulaComponent {
	formula := element.Div(element.Text(tex)).Element()
	formula.AddAttribute(formulaAttribute, blockDisplay)
	return &FormulaComponent{element: formula}
}

// Label names the formula for screen readers, in words, in place of the
// mathematics KaTeX writes for them.
func (formula *FormulaComponent) Label(words string) *FormulaComponent {
	formula.element.AddAttribute(labelAttribute, words)
	return formula
}

// Element returns the formula's element.
func (formula *FormulaComponent) Element() *element.HtmlElement { return formula.element }

// Component returns the formula as a component, to style it.
func (formula *FormulaComponent) Component() *components.Comp {
	return &components.Comp{El: formula.element}
}
