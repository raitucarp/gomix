package hyperscript

// Append adds value at the end of the result of the command before; To
// adds it to text, an array, a set or an element instead.
func Append(value Expression) *AppendCommand { return &AppendCommand{value: value} }

// AppendCommand adds a value at the end of another.
type AppendCommand struct {
	value  Expression
	target Expression
}

// To adds the value at the end of target.
func (append *AppendCommand) To(target Expression) *AppendCommand {
	append.target = target
	return append
}

// HyperscriptCommand is the hyperscript that appends.
func (append *AppendCommand) HyperscriptCommand() string {
	written := "append " + operand(append.value)
	if append.target != nil {
		written += " to " + operand(append.target)
	}
	return written
}
