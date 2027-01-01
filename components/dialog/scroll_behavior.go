package dialog

import "github.com/raitucarp/gomix/components/ui"

// ScrollBehavior is what scrolls when a dialog's content is taller than
// the viewport.
type ScrollBehavior string

const (
	// ScrollBehaviorInside keeps the dialog within the viewport and scrolls its
	// body.
	ScrollBehaviorInside ScrollBehavior = "inside"
	// ScrollBehaviorOutside lets the dialog grow and scrolls the overlay around it.
	ScrollBehaviorOutside ScrollBehavior = "outside"
)

// keyScrollBehavior is the recipe key of the scroll behaviour,
// data-scroll-behavior.
const keyScrollBehavior ui.VariantKey = "scroll-behavior"
