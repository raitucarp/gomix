package hyperscript

// Tell runs commands with target as You, the element commands act on when
// given none.
func Tell(target Expression, commands ...Command) Command {
	return command("tell " + operand(target) + " " + body(commands) + " end")
}
