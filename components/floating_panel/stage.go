package floating_panel

// Stage is how much of the window a floating panel takes.
type Stage string

const (
	// StageDefault is the panel at its own size and position.
	StageDefault Stage = "default"
	// StageMinimized shows only the panel's header.
	StageMinimized Stage = "minimized"
	// StageMaximized fills the window.
	StageMaximized Stage = "maximized"
)
