package hyperscript

import "strings"

// NewFunction declares a function of its own that takes parameters
// arguments, which its commands read with Parameter.
func NewFunction(parameters int) *Function {
	function := &Function{name: GeneratedName("Function")}
	for range parameters {
		function.parameters = append(function.parameters, plain(GeneratedName("Parameter")))
	}
	return function
}

// Function is a function a script defines with Def and calls with Call.
type Function struct {
	name       string
	parameters []Value
}

// Parameter is the function's parameter at index, from zero.
func (function *Function) Parameter(index int) Value { return function.parameters[index] }

// Call calls the function with arguments, and is what it returns. Commands
// read it with Call or Get, or wherever a value goes.
func (function *Function) Call(arguments ...Expression) Value {
	return plain(function.name + "(" + list(arguments) + ")")
}

// Def defines what the function does.
func (function *Function) Def(commands ...Command) *FunctionFeature {
	names := make([]string, len(function.parameters))
	for index, parameter := range function.parameters {
		names[index] = parameter.source
	}
	return &FunctionFeature{
		HandlerFeature: HandlerFeature{
			opening:  "def " + function.name + "(" + strings.Join(names, ", ") + ")",
			commands: commands,
		},
	}
}

// FunctionFeature is a function's definition.
type FunctionFeature struct {
	HandlerFeature
}

// Catch runs commands body gives when a command fails, given what it
// threw.
func (definition *FunctionFeature) Catch(body func(thrown Value) []Command) *FunctionFeature {
	definition.HandlerFeature.Catch(body)
	return definition
}

// Finally runs commands at the end, whether or not one failed.
func (definition *FunctionFeature) Finally(commands ...Command) *FunctionFeature {
	definition.HandlerFeature.Finally(commands...)
	return definition
}
