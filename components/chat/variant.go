package chat

// Variant is the look of a chat's frame.
type Variant string

const (
	// Outline draws a border around the chat.
	Outline Variant = "outline"
	// Elevated lifts the chat off the page with a shadow.
	Elevated Variant = "elevated"
	// Borderless draws no frame, for a chat that fills its page.
	Borderless Variant = "borderless"
)
