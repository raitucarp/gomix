package inline_edit

// Activation is what starts editing from the preview.
type Activation string

const (
	// ActivationFocus edits as soon as the preview gets focus.
	ActivationFocus Activation = "focus"
	// ActivationClick edits on a click.
	ActivationClick Activation = "click"
	// ActivationDoubleClick edits on a double click, so a single click can
	// select the text.
	ActivationDoubleClick Activation = "dblclick"
	// ActivationNone edits only from an EditTrigger.
	ActivationNone Activation = "none"
)
