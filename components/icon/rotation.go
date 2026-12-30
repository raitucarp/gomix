package icon

// Rotation turns an icon by a quarter, half or three quarters of a turn.
type Rotation string

const (
	Rotate90  Rotation = "90"
	Rotate180 Rotation = "180"
	Rotate270 Rotation = "270"
)
