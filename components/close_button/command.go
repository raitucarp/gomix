package close_button

// Command is how a close button closes its CommandFor target.
type Command string

const (
	// CommandClose closes a dialog.
	CommandClose Command = "close"
	// CommandRequestClose asks a dialog to close, which it may refuse.
	CommandRequestClose Command = "request-close"
	// CommandHidePopover closes a popover.
	CommandHidePopover Command = "hide-popover"
)
