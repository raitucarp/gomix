package hyperscript

// Empty takes out everything inside target: its children, or the items
// of a collection. Clear is the same.
func Empty(target Expression) Command { return command("empty " + operand(target)) }

// Focus moves the keyboard's focus to target.
func Focus(target Expression) Command { return command("focus " + operand(target)) }

// Blur takes the keyboard's focus from target.
func Blur(target Expression) Command { return command("blur " + operand(target)) }

// SelectText selects the text of target, an input or text area.
func SelectText(target Expression) Command { return command("select " + operand(target)) }

// Reset puts a form, or a control, back to the values it started with.
func Reset(target Expression) Command { return command("reset " + operand(target)) }

// Open opens target: a dialog as a modal, a details element, or a
// popover.
func Open(target Expression) Command { return command("open " + operand(target)) }

// Close closes target: a dialog, a details element, or a popover.
func Close(target Expression) Command { return command("close " + operand(target)) }

// OpenFullscreen shows target on the whole screen.
func OpenFullscreen(target Expression) Command {
	return command("open fullscreen " + operand(target))
}

// CloseFullscreen leaves the whole screen.
func CloseFullscreen() Command { return command("close fullscreen") }
