package hyperscript

// Set writes value to target: a variable, a property, an attribute or a
// style.
func Set(target Assignable, value Expression) Command {
	return command("set " + target.HyperscriptExpression() + " to " + value.HyperscriptExpression())
}

// SetOn writes each field as a property of target.
func SetOn(target Expression, fields ...Field) Command {
	return command("set " + Object(fields...).HyperscriptExpression() + " on " + operand(target))
}

// Default writes value to target only when target has no value yet.
func Default(target Assignable, value Expression) Command {
	return command("default " + target.HyperscriptExpression() + " to " + value.HyperscriptExpression())
}

// Swap exchanges the values of two places.
func Swap(first Assignable, second Assignable) Command {
	return command("swap " + first.HyperscriptExpression() + " with " + second.HyperscriptExpression())
}
