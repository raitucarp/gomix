package hyperscript

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/internal/generatedname"
	"golang.org/x/net/html"
)

// NewComponent declares an element of your own, made from a template:
// each copy of it on the page fills the template, and fills it again as
// the values it reads change. It needs ExtensionComponent.
func NewComponent() *ComponentTemplate {
	tag := element.Script().Type(templateType)
	name := "gomix-component-" + generatedname.Number()
	tag.Element().AddAttribute("component", name)
	return &ComponentTemplate{element: tag.Element(), name: name}
}

// ComponentTemplate is the template of an element of your own.
type ComponentTemplate struct {
	element *element.HtmlElement
	name    string
}

// Element returns the template's script element. Its hyperscript runs in
// each copy, as the copy starts.
func (template *ComponentTemplate) Element() *element.HtmlElement { return template.element }

// Render writes the template's script element, as a page writes it.
func (template *ComponentTemplate) Render() string { return components.Render(template) }

// Content gives the template its parts, in order.
func (template *ComponentTemplate) Content(parts ...TemplatePart) *ComponentTemplate {
	setContent(template.element, parts)
	return template
}

// Input declares a value a copy is given through an attribute, read inside
// the component as the value.
func (template *ComponentTemplate) Input() ComponentInput {
	return ComponentInput{name: "gomix-input-" + generatedname.Number()}
}

// ComponentInput is a value given to each copy of a component.
type ComponentInput struct {
	name string
}

// HyperscriptExpression reads the value inside the component.
func (input ComponentInput) HyperscriptExpression() string {
	return "attrs[" + quote(input.name) + "]"
}

// Use makes a copy of the component, with values for its inputs and
// children for its slots.
func (template *ComponentTemplate) Use(inputs []InputValue, children ...element.IsElement) components.IsComponent {
	instance := element.CreateElementByNode(&html.Node{Type: html.ElementNode, Data: template.name})
	for _, given := range inputs {
		instance.AddAttribute(given.input.name, given.value.HyperscriptExpression())
	}
	instance.Children(children...)
	return &components.Comp{El: instance}
}

// InputValue is the value a copy gives an input.
type InputValue struct {
	input ComponentInput
	value Expression
}

// Given gives input its value, read where the copy is used.
func (input ComponentInput) Given(value Expression) InputValue {
	return InputValue{input: input, value: value}
}

// Slot is where a component puts the children a copy is given.
func Slot() TemplatePart {
	return Markup(&components.Comp{El: element.CreateElementByNode(&html.Node{Type: html.ElementNode, Data: "slot"})})
}

// NewSlot declares a slot of its own, for children given to a place of
// their own in the component.
func NewSlot() NamedSlot { return NamedSlot{name: GeneratedName("Slot")} }

// NamedSlot is a place in a component for chosen children.
type NamedSlot struct {
	name string
}

// Place is where the slot's children go in the template.
func (slot NamedSlot) Place() TemplatePart {
	place := element.CreateElementByNode(&html.Node{Type: html.ElementNode, Data: "slot"})
	place.AddAttribute("name", slot.name)
	return Markup(&components.Comp{El: place})
}

// Fill marks child as going to the slot, when given to a copy.
func (slot NamedSlot) Fill(child components.IsComponent) components.IsComponent {
	child.Element().AddAttribute("slot", slot.name)
	return child
}
