package state

import "github.com/raitucarp/gomix/components"

// Target is the element a command acts on.
type Target struct {
	reference string
}

// Itself is the component the reaction belongs to.
func Itself() Target { return Target{reference: "me"} }

// Element is component, wherever it is on the page. A component with no
// id is given one of its own, so the page never depends on an id typed in
// two places.
func Element(component components.IsComponent) Target {
	element := component.Element()
	id := element.GetAttribute("id")
	if id == "" {
		id = generatedName("Element")
		element.Id(id)
	}
	return Target{reference: "#{" + literal(id) + "}"}
}
