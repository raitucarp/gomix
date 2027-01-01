package call_to_action

// Layout is how a call to action arranges its text and actions.
type Layout string

const (
	// LayoutCentered centers the text, with the actions under it.
	LayoutCentered Layout = "centered"
	// LayoutSplit sets the text at the start and the actions at the end
	// on wide screens, under the text on narrow ones.
	LayoutSplit Layout = "split"
)
