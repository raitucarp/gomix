package icon_button

// Command is what an invoker icon button asks its target (see
// CommandFor) to do.
type Command string

const (
	// CommandShowModal opens a dialog as a modal.
	CommandShowModal Command = "show-modal"
	// CommandClose closes a dialog.
	CommandClose Command = "close"
	// CommandRequestClose asks a dialog to close, which it may refuse.
	CommandRequestClose Command = "request-close"
	// CommandShowPopover opens a popover.
	CommandShowPopover Command = "show-popover"
	// CommandHidePopover closes a popover.
	CommandHidePopover Command = "hide-popover"
	// CommandTogglePopover opens a popover, or closes it when open.
	CommandTogglePopover Command = "toggle-popover"
)
