package hyperscript

// Put places value somewhere: into a variable, a property or an element,
// or before, after, or at the start or end of an element.
func Put(value Expression) *PutCommand { return &PutCommand{value: value} }

// PutCommand places a value.
type PutCommand struct {
	value    Expression
	position string
	target   Expression
}

// Into replaces target's content, or sets target, with the value.
func (put *PutCommand) Into(target Expression) *PutCommand { return put.at("into", target) }

// Before places the value just before target, outside it.
func (put *PutCommand) Before(target Expression) *PutCommand { return put.at("before", target) }

// After places the value just after target, outside it.
func (put *PutCommand) After(target Expression) *PutCommand { return put.at("after", target) }

// AtStartOf places the value inside target, before its content.
func (put *PutCommand) AtStartOf(target Expression) *PutCommand {
	return put.at("at the start of", target)
}

// AtEndOf places the value inside target, after its content.
func (put *PutCommand) AtEndOf(target Expression) *PutCommand {
	return put.at("at the end of", target)
}

func (put *PutCommand) at(position string, target Expression) *PutCommand {
	put.position = position
	put.target = target
	return put
}

// HyperscriptCommand is the hyperscript that puts.
func (put *PutCommand) HyperscriptCommand() string {
	if put.target == nil {
		return "put " + operand(put.value) + " into me"
	}
	return "put " + operand(put.value) + " " + put.position + " " + operand(put.target)
}
