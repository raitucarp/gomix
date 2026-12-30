package flex

// Direction is the axis a flex lays its children along.
type Direction string

const (
	// DirectionRow lays children out side by side, in the text direction.
	DirectionRow Direction = "row"
	// DirectionColumn lays children out from top to bottom.
	DirectionColumn Direction = "column"
	// DirectionRowReverse lays children out side by side, last first.
	DirectionRowReverse Direction = "row-reverse"
	// DirectionColumnReverse lays children out from bottom to top.
	DirectionColumnReverse Direction = "column-reverse"
)
