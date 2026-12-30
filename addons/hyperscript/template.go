package hyperscript

import (
	"strings"
	"sync"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// templateType is the type of script hyperscript reads templates from.
const templateType = "text/hyperscript-template"

// NewTemplate declares a template Render fills: HTML with values read
// into it and parts that repeat or show only when a condition holds.
// Content gives it its parts; Parameter declares what Render passes in.
func NewTemplate() *TemplateScript {
	tag := element.Script().Type(templateType)
	tag.Element().Id(GeneratedName("Template"))
	return &TemplateScript{element: tag.Element()}
}

// TemplateScript is a template on the page.
type TemplateScript struct {
	element *element.HtmlElement
}

// Element returns the template's script element.
func (template *TemplateScript) Element() *element.HtmlElement { return template.element }

// Render writes the template's script element.
func (template *TemplateScript) Render() string { return template.element.Render() }

// HyperscriptExpression reads the template, for Render.
func (template *TemplateScript) HyperscriptExpression() string {
	return "#{" + quote(template.element.GetAttribute("id")) + "}"
}

// Parameter declares a value Render passes in, read inside the template.
func (template *TemplateScript) Parameter() Value { return plain(GeneratedName("Parameter")) }

// Content gives the template its parts, in order.
func (template *TemplateScript) Content(parts ...TemplatePart) *TemplateScript {
	setContent(template.element, parts)
	return template
}

// setContent writes parts as the text of a template's script element.
func setContent(script *element.HtmlElement, parts []TemplatePart) {
	var written strings.Builder
	writeParts(&written, parts)
	script.GetNode().FirstChild = nil
	script.GetNode().LastChild = nil
	script.Children(element.Text("\n" + written.String()))
}

// Passing gives parameter its value, for Render.
func Passing(parameter Value, value Expression) Field {
	return Field{name: PropertyName(parameter.source), value: value}
}

// TemplatePart is a part of a template: markup, a condition or a loop.
type TemplatePart interface {
	writeTemplate(written *strings.Builder)
}

// writeParts writes parts one after another.
func writeParts(written *strings.Builder, parts []TemplatePart) {
	for _, part := range parts {
		part.writeTemplate(written)
	}
}

// Markup is a component, written into the template as HTML. Text and
// attribute values of it made with Interpolate are read as the template
// fills.
func Markup(component components.IsComponent) TemplatePart {
	return markup{component: component}
}

type markup struct {
	component components.IsComponent
}

func (part markup) writeTemplate(written *strings.Builder) {
	written.WriteString(fillInterpolations(part.component.Element().Render()) + "\n")
}

// Around writes component's opening tag, then parts, then its closing tag,
// so the parts go inside it: list items inside a list, say. The component's
// own children come first.
func Around(component components.IsComponent, parts ...TemplatePart) TemplatePart {
	return around{component: component, parts: parts}
}

type around struct {
	component components.IsComponent
	parts     []TemplatePart
}

func (part around) writeTemplate(written *strings.Builder) {
	marker := GeneratedName("Inside") + "x"
	part.component.Element().Children(element.Text(marker))
	rendered := fillInterpolations(part.component.Element().Render())
	opening, closing, _ := strings.Cut(rendered, marker)
	written.WriteString(opening + "\n")
	writeParts(written, part.parts)
	written.WriteString(closing + "\n")
}

// Interpolate is text that stands for expression in a template's Markup:
// put it in a text or an attribute value, and the template writes the
// value there, escaped as HTML.
func Interpolate(expression Expression) string {
	return interpolation("${" + expression.HyperscriptExpression() + "}")
}

// InterpolateUnescaped is Interpolate for a value that is HTML already,
// written as it is.
func InterpolateUnescaped(expression Expression) string {
	return interpolation("${unescaped " + expression.HyperscriptExpression() + "}")
}

// interpolations holds the expression each interpolation stands for.
var interpolations sync.Map

// interpolation gives source a name of its own that rendering HTML leaves
// as it is, to swap back after.
func interpolation(source string) string {
	name := GeneratedName("Interpolation") + "x"
	interpolations.Store(name, source)
	return name
}

// fillInterpolations swaps every interpolation's name in rendered for its
// expression.
func fillInterpolations(rendered string) string {
	interpolations.Range(func(name, source any) bool {
		rendered = strings.ReplaceAll(rendered, name.(string), source.(string))
		return true
	})
	return rendered
}

// TemplateIf writes parts only when condition holds.
func TemplateIf(condition Expression, parts ...TemplatePart) *TemplateCondition {
	return &TemplateCondition{condition: condition, parts: parts}
}

// TemplateCondition writes parts when its condition holds, or Else's when
// it does not.
type TemplateCondition struct {
	condition Expression
	parts     []TemplatePart
	otherwise []TemplatePart
}

// Else writes parts when the condition does not hold.
func (condition *TemplateCondition) Else(parts ...TemplatePart) *TemplateCondition {
	condition.otherwise = parts
	return condition
}

func (condition *TemplateCondition) writeTemplate(written *strings.Builder) {
	written.WriteString("#if " + condition.condition.HyperscriptExpression() + "\n")
	writeParts(written, condition.parts)
	if len(condition.otherwise) > 0 {
		written.WriteString("#else\n")
		writeParts(written, condition.otherwise)
	}
	written.WriteString("#end\n")
}

// TemplateFor writes the parts body gives for each item of collection.
func TemplateFor(collection Expression, body func(item Value) []TemplatePart) *TemplateLoop {
	item := plain(GeneratedName("Item"))
	return &TemplateLoop{item: item, collection: collection, parts: body(item)}
}

// TemplateLoop writes its parts for each item of a collection.
type TemplateLoop struct {
	item       Value
	collection Expression
	filter     Expression
	parts      []TemplatePart
	otherwise  []TemplatePart
}

// Where writes only the items for which condition, given the item, holds.
func (loop *TemplateLoop) Where(condition func(item Value) Expression) *TemplateLoop {
	loop.filter = condition(loop.item)
	return loop
}

// Else writes parts when the collection is empty or missing.
func (loop *TemplateLoop) Else(parts ...TemplatePart) *TemplateLoop {
	loop.otherwise = parts
	return loop
}

func (loop *TemplateLoop) writeTemplate(written *strings.Builder) {
	written.WriteString("#for " + loop.item.source + " in " + operand(loop.collection))
	if loop.filter != nil {
		written.WriteString(" where " + loop.filter.HyperscriptExpression())
	}
	written.WriteString("\n")
	writeParts(written, loop.parts)
	if len(loop.otherwise) > 0 {
		written.WriteString("#else\n")
		writeParts(written, loop.otherwise)
	}
	written.WriteString("#end\n")
}

// TemplateBreak stops the loop it is in.
func TemplateBreak() TemplatePart { return directive("#break") }

// TemplateContinue goes on to the loop's next item.
func TemplateContinue() TemplatePart { return directive("#continue") }

type directive string

func (part directive) writeTemplate(written *strings.Builder) {
	written.WriteString(string(part) + "\n")
}
