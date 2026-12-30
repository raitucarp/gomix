package hyperscript

// If runs commands when condition is true. ElseIf and Else add what runs
// otherwise.
func If(condition Expression, commands ...Command) *IfCommand {
	return &IfCommand{branches: []branch{{condition: condition, commands: commands}}}
}

// IfCommand runs the commands of the first branch whose condition is true.
type IfCommand struct {
	branches  []branch
	otherwise []Command
}

// branch is a condition and the commands it runs.
type branch struct {
	condition Expression
	commands  []Command
}

// ElseIf runs commands when the conditions before are false and condition
// is true.
func (choice *IfCommand) ElseIf(condition Expression, commands ...Command) *IfCommand {
	choice.branches = append(choice.branches, branch{condition: condition, commands: commands})
	return choice
}

// Else runs commands when every condition is false.
func (choice *IfCommand) Else(commands ...Command) *IfCommand {
	choice.otherwise = commands
	return choice
}

// HyperscriptCommand is the hyperscript that chooses.
func (choice *IfCommand) HyperscriptCommand() string {
	written := ""
	for index, each := range choice.branches {
		if index > 0 {
			written += " else "
		}
		written += "if " + each.condition.HyperscriptExpression() + " then " + body(each.commands)
	}
	if len(choice.otherwise) > 0 {
		written += " else " + body(choice.otherwise)
	}
	return written + " end"
}
