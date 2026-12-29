package qr_code

// matrix is the grid of a QR code's modules, dark or light, and which of
// them belong to function patterns rather than data.
type matrix struct {
	size     int
	dark     [][]bool
	function [][]bool
}

// newMatrix returns an empty grid for a code of version.
func newMatrix(version int) *matrix {
	size := sideLength(version)
	grid := &matrix{size: size, dark: make([][]bool, size), function: make([][]bool, size)}
	for row := range size {
		grid.dark[row] = make([]bool, size)
		grid.function[row] = make([]bool, size)
	}
	return grid
}

// setFunction sets a function pattern module, at column x and row y.
func (grid *matrix) setFunction(x, y int, dark bool) {
	grid.dark[y][x] = dark
	grid.function[y][x] = true
}

// clone returns a copy of the grid.
func (grid *matrix) clone() *matrix {
	copied := &matrix{size: grid.size, dark: make([][]bool, grid.size), function: grid.function}
	for row := range grid.size {
		copied.dark[row] = append([]bool{}, grid.dark[row]...)
	}
	return copied
}
