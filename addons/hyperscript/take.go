package hyperscript

// Take moves classes to one element from the others that have them, as a
// tab takes the class that marks it chosen. From names the others, and For
// the element that takes them, the element the script belongs to unless
// given.
func Take(classes ...ClassName) *TakeCommand {
	what := make([]Expression, len(classes))
	for index, class := range classes {
		what[index] = class
	}
	return &TakeCommand{what: spaced(what), classes: true}
}

// TakeAttribute moves an attribute to one element from the others that
// have it, such as aria-selected. The element that takes it gets it with
// no value, or Valued's.
func TakeAttribute(attribute AttributeName) *TakeCommand {
	return &TakeCommand{what: "@" + string(attribute)}
}

// TakeCommand moves classes or an attribute to one element.
type TakeCommand struct {
	what    string
	classes bool
	value   string
	source  Expression
	leaving Expression
	taker   Expression
}

// Valued gives the element that takes the attribute this value.
func (take *TakeCommand) Valued(value string) *TakeCommand {
	take.value = value
	return take
}

// From takes them from the elements of source.
func (take *TakeCommand) From(source Expression) *TakeCommand {
	take.source = source
	return take
}

// Leaving leaves the others with something in place of what was taken:
// a class, for Take, or a value of the attribute, for TakeAttribute. For
// an attribute it needs From.
func (take *TakeCommand) Leaving(left Expression) *TakeCommand {
	take.leaving = left
	return take
}

// For gives them to taker instead of the element the script belongs to.
func (take *TakeCommand) For(taker Expression) *TakeCommand {
	take.taker = taker
	return take
}

// HyperscriptCommand is the hyperscript that takes.
func (take *TakeCommand) HyperscriptCommand() string {
	written := "take " + take.what
	if take.value != "" {
		written += "=" + quote(take.value)
	}
	if take.classes && take.leaving != nil {
		written += " with " + operand(take.leaving)
	}
	if take.source != nil {
		written += " from " + operand(take.source)
		if !take.classes && take.leaving != nil {
			written += " giving " + operand(take.leaving)
		}
	}
	if take.taker != nil {
		written += " for " + operand(take.taker)
	}
	return written
}
