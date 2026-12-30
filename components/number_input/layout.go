package number_input

// Layout is where a number input's step buttons sit.
type Layout string

const (
	// Stacked stacks small up and down buttons inside the field's end.
	Stacked Layout = "stacked"
	// Stepper puts a minus button before the field and a plus button after
	// it, large enough for touch.
	Stepper Layout = "stepper"
)

// keyLayout is the variant key that holds the layout.
const keyLayout VariantKey = "layout"
