package presence

import "github.com/raitucarp/gomix/components/ui"

// The stages of the transition: the classes Alpine puts on the content as
// it enters and leaves, each styled by the recipe.
const (
	// partEnter and partLeave hold for the whole of entering and leaving.
	partEnter = "enter"
	partLeave = "leave"
	// partAway is the look of the content when it is not present: where
	// it enters from and leaves to.
	partAway = "away"
	// partHere is the look of present content.
	partHere = "here"
)

// The variant keys of a presence.
const (
	keyAnimation ui.VariantKey = "animation"
	keySpeed     ui.VariantKey = "speed"
)
