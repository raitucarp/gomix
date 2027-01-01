package tabs

import "github.com/raitucarp/gomix/components/ui"

// The parts of tabs, each a class and data-part on its element.
const (
	partList      = "list"
	partTrigger   = "trigger"
	partIndicator = "indicator"
	partContent   = "content"
)

// keyFitted is the variant key of tabs that share the list's width.
const keyFitted ui.VariantKey = "fitted"

// keyScrollable is the variant key of a list that scrolls sideways.
const keyScrollable ui.VariantKey = "scrollable"
