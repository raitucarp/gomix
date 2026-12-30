package hyperscript

import "strings"

// NewBehavior declares a behavior of its own: features many elements can
// install. It takes parameters arguments, which its features read with
// Parameter.
func NewBehavior(parameters int) *Behavior {
	behavior := &Behavior{name: GeneratedName("Behavior")}
	for range parameters {
		behavior.parameters = append(behavior.parameters, plain(GeneratedName("Parameter")))
	}
	return behavior
}

// Behavior is a set of features elements install.
type Behavior struct {
	name       string
	parameters []Value
}

// Parameter is the behavior's parameter at index, from zero.
func (behavior *Behavior) Parameter(index int) Value { return behavior.parameters[index] }

// Define says what the behavior does. Put the definition in a
// Definitions script on the page.
func (behavior *Behavior) Define(parts ...Feature) Feature {
	names := make([]string, len(behavior.parameters))
	for index, parameter := range behavior.parameters {
		names[index] = parameter.source
	}
	return feature("behavior " + behavior.name + "(" + strings.Join(names, ", ") + ")\n" + features(parts) + "\nend")
}

// Install gives an element the behavior, with arguments for its
// parameters in order.
func (behavior *Behavior) Install(arguments ...Expression) Feature {
	written := make([]string, len(arguments))
	for index, argument := range arguments {
		written[index] = behavior.parameters[index].source + ": " + argument.HyperscriptExpression()
	}
	return feature("install " + behavior.name + "(" + strings.Join(written, ", ") + ")")
}
