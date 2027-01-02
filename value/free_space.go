package value

// FreeSpace is a share of the space a grid has left once its other tracks
// are sized, in the fr unit: FreeSpace(1) is 1fr, and a FreeSpace(2) track
// gets twice the space of a FreeSpace(1) one.
func FreeSpace[T Numeric](share T) *Unit[T] {
	return &Unit[T]{value: share, suffix: "fr"}
}
