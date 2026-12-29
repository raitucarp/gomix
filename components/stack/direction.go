package stack

// Direction is the axis a stack lays its children along.
type Direction string

const (
	// DirectionColumn stacks children from top to bottom, the default.
	DirectionColumn Direction = "column"
	// DirectionRow stacks children side by side, in the text direction.
	DirectionRow Direction = "row"
	// DirectionColumnReverse stacks children from bottom to top.
	DirectionColumnReverse Direction = "column-reverse"
	// DirectionRowReverse stacks children side by side, last first.
	DirectionRowReverse Direction = "row-reverse"
)

// horizontal reports whether the direction lays children side by side.
func (direction Direction) horizontal() bool {
	return direction == DirectionRow || direction == DirectionRowReverse
}
