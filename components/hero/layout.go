package hero

// Layout is how a hero arranges its text and media.
type Layout string

const (
	// LayoutCentered centers the text, with the media under it.
	LayoutCentered Layout = "centered"
	// LayoutSplit sets the text at the start and the media beside it on
	// wide screens, under it on narrow ones.
	LayoutSplit Layout = "split"
)
