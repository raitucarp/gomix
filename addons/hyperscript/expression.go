package hyperscript

// Expression is something hyperscript reads: a value, a reference to
// elements, a variable or the result of an operator.
type Expression interface {
	// HyperscriptExpression is the hyperscript that reads it.
	HyperscriptExpression() string
}

// Assignable is an expression a command can write to: a variable, a
// property, an attribute or a style.
type Assignable interface {
	Expression
	// HyperscriptAssignable marks the expression as one that can be
	// written to.
	HyperscriptAssignable()
}

// Value is an expression written for hyperscript. Its methods build
// larger expressions from it: properties, operators and collections.
type Value struct {
	source string
	// compound is true for an expression built with an operator, which is
	// put in parentheses where it is read as part of another.
	compound bool
	// converted is true for an expression ending in a conversion, so that
	// another conversion is piped after it.
	converted bool
}

// HyperscriptExpression is the hyperscript that reads the value.
func (value Value) HyperscriptExpression() string { return value.source }

// Place is a value that can be written to.
type Place struct {
	Value
}

// HyperscriptAssignable marks the place as one that can be written to.
func (place Place) HyperscriptAssignable() {}

// plain is a value read as it is written.
func plain(source string) Value { return Value{source: source} }

// place is a place read as it is written.
func place(source string) Place { return Place{Value: plain(source)} }

// compound is a value built with an operator.
func compound(source string) Value { return Value{source: source, compound: true} }

// operand writes expression to be read as part of another: in
// parentheses when it was built with an operator.
func operand(expression Expression) string {
	if value, isValue := asValue(expression); isValue && value.compound {
		return "(" + value.source + ")"
	}
	return expression.HyperscriptExpression()
}

// asValue finds the Value an expression is, when it is one.
func asValue(expression Expression) (Value, bool) {
	switch value := expression.(type) {
	case Value:
		return value, true
	case Place:
		return value.Value, true
	}
	return Value{}, false
}

// read writes expression as hyperscript, or nothing for none.
func read(expression Expression) string {
	if expression == nil {
		return ""
	}
	return expression.HyperscriptExpression()
}

// list writes expressions separated by commas.
func list(expressions []Expression) string {
	written := ""
	for index, expression := range expressions {
		if index > 0 {
			written += ", "
		}
		written += expression.HyperscriptExpression()
	}
	return written
}
