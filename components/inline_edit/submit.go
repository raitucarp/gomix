package inline_edit

// Submit is what saves an edit.
type Submit string

const (
	// SubmitBoth saves on Enter and when focus leaves the field.
	SubmitBoth Submit = "both"
	// SubmitEnter saves only on Enter (Ctrl or Cmd with Enter in a
	// textarea).
	SubmitEnter Submit = "enter"
	// SubmitBlur saves only when focus leaves the field.
	SubmitBlur Submit = "blur"
	// SubmitNone saves only from a SubmitTrigger.
	SubmitNone Submit = "none"
)
