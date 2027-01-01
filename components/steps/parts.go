package steps

import "github.com/raitucarp/gomix/value"

// The parts of steps, each a class and data-part on its element.
const (
	partList             = "list"
	partItem             = "item"
	partTrigger          = "trigger"
	partIndicator        = "indicator"
	partNumber           = "number"
	partCheck            = "check"
	partText             = "text"
	partTitle            = "title"
	partDescription      = "description"
	partSeparator        = "separator"
	partContent          = "content"
	partCompletedContent = "completed-content"
	partPrevTrigger      = "prev-trigger"
	partNextTrigger      = "next-trigger"
)

// indicatorSize is the custom property holding the indicator's size, set
// by each size variant; the vertical separator lines up with its middle.
var indicatorSize = value.Property(indicatorSizeName)

// indicatorSizeName is the name of that custom property.
const indicatorSizeName = "gomix-steps-size"
