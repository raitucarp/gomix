package markdown

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// TagDefinition is a tag that Markdown renders as a gomix component, as
// MarkdownTag makes it.
type TagDefinition struct {
	name        string
	constructor reflect.Value
}

// Props are what a tag gives a constructor that takes them: the tag's
// attributes, by name in lower case, and what is inside it, ready to pass
// to any component's constructor.
type Props struct {
	Attributes map[string]string
	Children   []components.IsComponent
}

var (
	isElementType = reflect.TypeFor[element.IsElement]()
	propsType     = reflect.TypeFor[Props]()
	htmlElement   = reflect.TypeFor[*element.HtmlElement]()
)

// Tag names a tag and the constructor of the component it renders as. The
// constructor returns a component or element and takes either nothing,
// children, as Badge(children...) does, or Props. The tag's attributes call
// the component's methods: variant="solid" calls VariantSolid() or
// Variant("solid"), and an attribute with no value, such as closable,
// calls Closable(). Attributes no method takes are kept if they are an id,
// a title, a role, an aria- or a data- attribute.
//
// A tag's name matches in any case, as HTML's do. Naming an HTML element,
// such as blockquote or a, renders every such element of the Markdown as
// the component.
func Tag(name string, constructor any) TagDefinition {
	value := reflect.ValueOf(constructor)
	kind := value.Type()
	if kind.Kind() != reflect.Func || kind.NumOut() != 1 || !kind.Out(0).Implements(isElementType) {
		panic(fmt.Sprintf("markdown: the constructor of %s must be a function that returns a component or element, not %s", name, kind))
	}
	switch {
	case kind.NumIn() == 0:
	case kind.NumIn() == 1 && kind.In(0) == propsType:
	case kind.NumIn() == 1 && kind.IsVariadic() && htmlElement.Implements(kind.In(0).Elem()):
	default:
		panic(fmt.Sprintf("markdown: the constructor of %s must take nothing, children or Props, not %s", name, kind))
	}
	return TagDefinition{name: strings.ToLower(name), constructor: value}
}

// RegisterComponents renders the tags as their components wherever the
// Markdown holds them. Markdown inside a tag is read as Markdown when a
// blank line sets it apart from the tags, as CommonMark reads HTML blocks.
func (markdown *MarkdownComponent) RegisterComponents(tags ...TagDefinition) *MarkdownComponent {
	for _, tag := range tags {
		markdown.settings.tags[tag.name] = tag
	}
	return markdown
}

// make builds the tag's component from its attributes and children.
func (tag TagDefinition) make(attributes []html.Attribute, children []*element.HtmlElement, allowHTML bool) *element.HtmlElement {
	kind := tag.constructor.Type()
	var arguments []reflect.Value
	switch {
	case kind.NumIn() == 0:
	case kind.In(0) == propsType:
		props := Props{Attributes: map[string]string{}}
		for _, attribute := range attributes {
			props.Attributes[attribute.Key] = attribute.Val
		}
		for _, child := range children {
			props.Children = append(props.Children, child)
		}
		arguments = []reflect.Value{reflect.ValueOf(props)}
		attributes = nil
	default:
		for _, child := range children {
			arguments = append(arguments, reflect.ValueOf(child))
		}
	}
	made := tag.constructor.Call(arguments)[0]
	built := made.Interface().(element.IsElement).Element()
	if kind.NumIn() == 0 {
		for _, child := range children {
			built.Children(child)
		}
	}
	applyAttributes(made, built, attributes, allowHTML)
	return built
}
