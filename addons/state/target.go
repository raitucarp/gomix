package state

// Target is the element a command acts on.
type Target struct {
	reference string
}

// Itself is the component the reaction belongs to.
func Itself() Target { return Target{reference: "me"} }

// ElementById is the element whose id is id.
func ElementById(id string) Target { return Target{reference: "#{" + literal(id) + "}"} }
