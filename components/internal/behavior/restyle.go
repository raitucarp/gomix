package behavior

import (
	"slices"
	"strings"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// styleAttributePrefix starts the attributes that hold an element's style
// declarations, one attribute per variant.
const styleAttributePrefix = "data-style-"

// restyle applies props to target, first dropping the declarations target
// already has for the same properties in the same variants. Element.Style
// appends, so a behaviour applied again (Anchor with a new placement)
// would otherwise leave each property declared twice.
func restyle(target *element.HtmlElement, props ...styles.ApplyProp) {
	written := element.Div().Element().Style(props...)
	for _, attribute := range written.GetNode().Attr {
		if !strings.HasPrefix(attribute.Key, styleAttributePrefix) {
			continue
		}
		replaced := propertyNames(attribute.Val)
		kept := slices.DeleteFunc(strings.Split(target.GetAttribute(attribute.Key), ";"), func(declaration string) bool {
			return declaration == "" || slices.Contains(replaced, propertyName(declaration))
		})
		// Emptied rather than removed, so the attribute keeps its place.
		target.AddAttribute(attribute.Key, strings.Join(kept, ";"))
	}
	target.Style(props...)
}

// propertyNames lists the properties of declarations written as
// "property:value;property:value".
func propertyNames(declarations string) []string {
	var names []string
	for declaration := range strings.SplitSeq(declarations, ";") {
		names = append(names, propertyName(declaration))
	}
	return names
}

// propertyName returns the property of a declaration written as
// "property:value".
func propertyName(declaration string) string {
	name, _, _ := strings.Cut(declaration, ":")
	return name
}
