package hyperscript

// Return leaves the handler or function, giving back value.
func Return(value Expression) Command { return command("return " + value.HyperscriptExpression()) }

// Exit leaves the handler or function, giving back nothing.
func Exit() Command { return command("exit") }

// Throw fails with value, which a function's Catch, or an exception
// handler, receives.
func Throw(value Expression) Command { return command("throw " + value.HyperscriptExpression()) }

// Halt stops the event from going further and from doing what the browser
// would do with it, and leaves the handler.
func Halt() Command { return command("halt") }

// HaltBubbling stops the event from going further and leaves the handler.
func HaltBubbling() Command { return command("halt bubbling") }

// HaltDefault stops the browser doing what it would with the event, such
// as following a link, and leaves the handler.
func HaltDefault() Command { return command("halt default") }

// HaltEvent stops the event from going further and from doing what the
// browser would do with it, and carries on with the handler.
func HaltEvent() Command { return command("halt the event") }

// HaltEventBubbling stops the event from going further and carries on.
func HaltEventBubbling() Command { return command("halt the event's bubbling") }

// HaltEventDefault stops the browser doing what it would with the event,
// and carries on.
func HaltEventDefault() Command { return command("halt the event's default") }

// Breakpoint stops in the browser's debugger, when it is open.
func Breakpoint() Command { return command("breakpoint") }
