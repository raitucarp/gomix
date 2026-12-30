package hyperscript

// ForEach runs the commands body gives for each item of collection. body
// is given the item and its index, from zero.
func ForEach(collection Expression, body func(item Value, index Value) []Command) *LoopCommand {
	item, index := plain(GeneratedName("Item")), plain(GeneratedName("Index"))
	return &LoopCommand{
		opening:  "repeat for " + item.source + " in " + operand(collection) + " index " + index.source,
		commands: body(item, index),
	}
}

// RepeatEach runs commands for each item of collection, which they read
// as It.
func RepeatEach(collection Expression, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat in " + operand(collection), commands: commands}
}

// RepeatWhile runs commands again and again while condition is true,
// checking before each time.
func RepeatWhile(condition Expression, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat while " + condition.HyperscriptExpression(), commands: commands}
}

// RepeatUntil runs commands again and again until condition is true,
// checking before each time.
func RepeatUntil(condition Expression, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat until " + condition.HyperscriptExpression(), commands: commands}
}

// RepeatUntilEvent runs commands again and again until handler's event
// happens.
func RepeatUntilEvent(handler Handler, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat until event " + handler.HyperscriptHandler(), commands: commands}
}

// RepeatTimes runs commands count times.
func RepeatTimes(count Expression, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat " + operand(count) + " times", commands: commands}
}

// RepeatForever runs commands again and again, until Break, Return or Exit
// leaves.
func RepeatForever(commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat forever", commands: commands}
}

// RepeatThenWhile runs commands once, then again while condition is true.
func RepeatThenWhile(condition Expression, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat", commands: commands, closing: " while " + condition.HyperscriptExpression()}
}

// RepeatThenUntil runs commands once, then again until condition is true.
func RepeatThenUntil(condition Expression, commands ...Command) *LoopCommand {
	return &LoopCommand{opening: "repeat", commands: commands, closing: " until " + condition.HyperscriptExpression()}
}

// LoopCommand runs commands again and again.
type LoopCommand struct {
	opening   string
	commands  []Command
	closing   string
	otherwise []Command
}

// Else runs commands instead when the collection has no items.
func (loop *LoopCommand) Else(commands ...Command) *LoopCommand {
	loop.otherwise = commands
	return loop
}

// HyperscriptCommand is the hyperscript that loops.
func (loop *LoopCommand) HyperscriptCommand() string {
	written := loop.opening + " " + body(loop.commands) + loop.closing
	if len(loop.otherwise) > 0 {
		written += " else " + body(loop.otherwise)
	}
	return written + " end"
}

// Break leaves the loop it is in.
func Break() Command { return command("break") }

// Continue goes on to the loop's next time round.
func Continue() Command { return command("continue") }
