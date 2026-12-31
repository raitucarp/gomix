package hyperscript

// Call reads expression, usually a method or function call, and keeps the
// result as It.
func Call(expression Expression) Command {
	return command("call " + expression.HyperscriptExpression())
}

// Get reads expression and keeps the result as It.
func Get(expression Expression) Command { return command("get " + expression.HyperscriptExpression()) }

// Log writes values to the browser's console, or With's logger.
func Log(values ...Expression) *LogCommand { return &LogCommand{values: values} }

// LogCommand writes values to a console.
type LogCommand struct {
	values []Expression
	logger Expression
}

// With writes them with logger instead, such as console.error.
func (log *LogCommand) With(logger Expression) *LogCommand {
	log.logger = logger
	return log
}

// HyperscriptCommand is the hyperscript that logs.
func (log *LogCommand) HyperscriptCommand() string {
	written := "log " + list(log.values)
	if log.logger != nil {
		written += " with " + log.logger.HyperscriptExpression()
	}
	return written
}

// Beep writes values, with the source that reads them and their types, to
// the console.
func Beep(values ...Expression) Command { return command("beep! " + list(values)) }

// Console is the browser's console, for Log's With and its methods.
func Console() Value { return plain("console") }

// Methods of the console.
const (
	MethodError MethodName = "error"
	MethodInfo  MethodName = "info"
	MethodWarn  MethodName = "warn"
	MethodTable MethodName = "table"
	MethodDebug MethodName = "debug"
)
