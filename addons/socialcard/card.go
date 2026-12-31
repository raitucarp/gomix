package socialcard

import "image"

// Content is what a card shows. Every field may be left out but the title.
type Content struct {
	// Eyebrow names where the page sits, such as its section, above the
	// title.
	Eyebrow     string
	Title       string
	Description string
	// SiteName and Address sign the card at its foot.
	SiteName string
	Address  string
	// Picture is drawn beside the words, its margins cut away and the rest
	// fitted to its part of the card.
	Picture image.Image
}
