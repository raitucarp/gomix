package scroll_area

// Axis is the direction a scroll area scrolls in.
type Axis string

const (
	// AxisVertical scrolls up and down, the default.
	AxisVertical Axis = "vertical"
	// AxisHorizontal scrolls sideways; the content keeps its full width.
	AxisHorizontal Axis = "horizontal"
	// AxisBoth scrolls in both directions.
	AxisBoth Axis = "both"
)
