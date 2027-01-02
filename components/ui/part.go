package ui

import "github.com/raitucarp/gomix/element"

// Part marks el as a part of a component styled by r: it adds the part's
// class and the data-scope and data-part attributes. Marking the root part
// also sets every variant key to its default, which the component may then
// change with Set, except a default the recipe leaves unwritten (see
// RecipeImplicitDefault).
func (r *Recipe) Part(el *element.HtmlElement, part string) *element.HtmlElement {
	el.Class(r.ClassOf(part))
	el.AddAttribute(scopeAttribute, r.name)
	el.AddAttribute(partAttribute, part)
	if part == RootPart {
		for _, key := range r.keys {
			if value, ok := r.defaults[key]; ok && !r.unwritten(key) {
				el.AddAttribute(key.attribute(), value)
			}
		}
	}
	return el
}

// Set chooses the value of a variant key on a component's root element.
func (r *Recipe) Set(root *element.HtmlElement, key VariantKey, value string) {
	root.AddAttribute(key.attribute(), value)
}

// attribute is the data attribute that holds the key's value.
func (k VariantKey) attribute() string { return "data-" + string(k) }

const (
	scopeAttribute = "data-scope"
	partAttribute  = "data-part"
)
