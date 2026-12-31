package hyperscript

// Increment adds one to target, or By's amount: a variable, a property or
// an attribute.
func Increment(target Assignable) *StepCommand {
	return &StepCommand{verb: "increment", target: target}
}

// Decrement takes one from target, or By's amount.
func Decrement(target Assignable) *StepCommand {
	return &StepCommand{verb: "decrement", target: target}
}

// StepCommand adds to or takes from a number.
type StepCommand struct {
	verb   string
	target Assignable
	amount Expression
}

// By steps by amount instead of one.
func (step *StepCommand) By(amount Expression) *StepCommand {
	step.amount = amount
	return step
}

// HyperscriptCommand is the hyperscript that steps.
func (step *StepCommand) HyperscriptCommand() string {
	written := step.verb + " " + step.target.HyperscriptExpression()
	if step.amount != nil {
		written += " by " + operand(step.amount)
	}
	return written
}
