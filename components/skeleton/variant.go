package skeleton

// Variant is how a placeholder moves.
type Variant string

const (
	// Pulse fades the placeholder in and out; it is the default.
	Pulse Variant = "pulse"
	// Shine sweeps a highlight across the placeholder.
	Shine Variant = "shine"
	// Still does not move.
	Still Variant = "none"
)
