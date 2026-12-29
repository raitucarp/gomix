package card

// Variant is the look of a card.
type Variant string

const (
	// Elevated lifts the card off the page with a shadow.
	Elevated Variant = "elevated"
	// Outline draws a border around the card.
	Outline Variant = "outline"
	// Subtle tints the card's background.
	Subtle Variant = "subtle"
)
