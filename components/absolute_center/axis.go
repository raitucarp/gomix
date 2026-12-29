package absolute_center

// Axis is the direction an absolute center centres along.
type Axis string

const (
	// AxisBoth centres horizontally and vertically, the default.
	AxisBoth Axis = "both"
	// AxisHorizontal centres horizontally only.
	AxisHorizontal Axis = "horizontal"
	// AxisVertical centres vertically only.
	AxisVertical Axis = "vertical"
)

// keyAxis is the variant key of the axis.
const keyAxis VariantKey = "axis"
