package qr_code

// maskCount is the number of mask patterns a code can use.
const maskCount = 8

// masked reports whether mask flips the module at column x and row y.
func masked(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}

// applyMask flips the data modules that mask selects. Applying it twice
// undoes it.
func (grid *matrix) applyMask(mask int) {
	for y := range grid.size {
		for x := range grid.size {
			if !grid.function[y][x] && masked(mask, x, y) {
				grid.dark[y][x] = !grid.dark[y][x]
			}
		}
	}
}
