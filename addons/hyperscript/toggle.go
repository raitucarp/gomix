package hyperscript

// Toggle adds what is given where it is missing and takes it away where it
// is there: classes, or an attribute with Attribute or Attribute(...).Equal.
func Toggle(what ...Expression) *ToggleCommand {
	return &ToggleCommand{written: "toggle " + spaced(what)}
}

// ToggleBetween swaps between two classes or two attributes: whichever is
// there is replaced by the other.
func ToggleBetween(first Expression, second Expression) *ToggleCommand {
	return &ToggleCommand{written: "toggle between " + operand(first) + " and " + operand(second)}
}

// ToggleStyle shows and hides an element through a style: display,
// visibility or opacity. Between gives the values to go through.
func ToggleStyle(property StyleProperty) *ToggleStyleCommand {
	return &ToggleStyleCommand{property: property}
}

// ToggleValue moves target through values, one each time it runs, back to
// the first after the last.
func ToggleValue(target Assignable, values ...Expression) Command {
	return command("toggle " + target.HyperscriptExpression() + " between " + alternatives(values))
}

// ToggleCommand toggles classes or attributes.
type ToggleCommand struct {
	written  string
	target   Expression
	duration Expression
	until    Handler
}

// On toggles on target instead of the element the script belongs to.
func (toggle *ToggleCommand) On(target Expression) *ToggleCommand {
	toggle.target = target
	return toggle
}

// For toggles back once duration has passed.
func (toggle *ToggleCommand) For(duration Expression) *ToggleCommand {
	toggle.duration = duration
	return toggle
}

// Until toggles back when trigger happens.
func (toggle *ToggleCommand) Until(trigger Handler) *ToggleCommand {
	toggle.until = trigger
	return toggle
}

// HyperscriptCommand is the hyperscript that toggles.
func (toggle *ToggleCommand) HyperscriptCommand() string {
	written := toggle.written
	if toggle.target != nil {
		written += " on " + operand(toggle.target)
	}
	if toggle.duration != nil {
		written += " for " + toggle.duration.HyperscriptExpression()
	}
	if toggle.until != nil {
		written += " until " + toggle.until.HyperscriptHandler()
	}
	return written
}

// ToggleStyleCommand shows and hides an element through a style.
type ToggleStyleCommand struct {
	property StyleProperty
	target   Expression
	values   []Expression
}

// Of toggles the style of target instead.
func (toggle *ToggleStyleCommand) Of(target Expression) *ToggleStyleCommand {
	toggle.target = target
	return toggle
}

// Between moves the style through values instead of between shown and
// hidden.
func (toggle *ToggleStyleCommand) Between(values ...Expression) *ToggleStyleCommand {
	toggle.values = values
	return toggle
}

// HyperscriptCommand is the hyperscript that toggles the style.
func (toggle *ToggleStyleCommand) HyperscriptCommand() string {
	written := "toggle *" + string(toggle.property)
	if toggle.target != nil {
		written += " of " + operand(toggle.target)
	}
	if len(toggle.values) > 0 {
		written += " between " + alternatives(toggle.values)
	}
	return written
}

// alternatives writes values as hyperscript lists choices: a, b and c.
func alternatives(values []Expression) string {
	written := ""
	for index, value := range values {
		switch {
		case index == 0:
		case index == len(values)-1:
			written += " and "
		default:
			written += ", "
		}
		written += operand(value)
	}
	return written
}
