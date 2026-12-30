package hyperscript

// Remove takes away what is given: classes or an attribute from the
// element the script belongs to, or, given elements, the elements
// themselves. From takes them from another element.
func Remove(what ...Expression) *RemoveCommand { return &RemoveCommand{what: what} }

// RemoveCommand takes away classes, an attribute, styles or elements.
type RemoveCommand struct {
	what      []Expression
	source    Expression
	condition Expression
}

// From takes them from source instead.
func (remove *RemoveCommand) From(source Expression) *RemoveCommand {
	remove.source = source
	return remove
}

// When takes them only from the elements for which condition is true.
func (remove *RemoveCommand) When(condition Expression) *RemoveCommand {
	remove.condition = condition
	return remove
}

// HyperscriptCommand is the hyperscript that removes.
func (remove *RemoveCommand) HyperscriptCommand() string {
	written := "remove " + spaced(remove.what)
	if remove.source != nil {
		written += " from " + operand(remove.source)
	}
	if remove.condition != nil {
		written += " when " + remove.condition.HyperscriptExpression()
	}
	return written
}
