package qr_code

// drawFunctionPatterns draws everything but the data: the finder patterns
// in three corners, their separators, the timing patterns, the alignment
// patterns, the version information and space for the format
// information.
func (grid *matrix) drawFunctionPatterns(version int, level ErrorCorrection) {
	for index := range grid.size {
		grid.setFunction(6, index, index%2 == 0)
		grid.setFunction(index, 6, index%2 == 0)
	}

	last := grid.size - 4
	grid.drawFinder(3, 3)
	grid.drawFinder(last, 3)
	grid.drawFinder(3, last)

	positions := alignmentPositions(version)
	final := len(positions) - 1
	for row, y := range positions {
		for column, x := range positions {
			corner := row == 0 && column == 0 || row == 0 && column == final || row == final && column == 0
			if !corner {
				grid.drawAlignment(x, y)
			}
		}
	}

	grid.drawFormat(level, 0)
	grid.drawVersion(version)
}

// drawFinder draws a finder pattern and its light separator around the
// module at column x and row y.
func (grid *matrix) drawFinder(x, y int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			column, row := x+dx, y+dy
			if column < 0 || column >= grid.size || row < 0 || row >= grid.size {
				continue
			}
			distance := max(abs(dx), abs(dy))
			grid.setFunction(column, row, distance != 2 && distance != 4)
		}
	}
}

// drawAlignment draws an alignment pattern around the module at column x
// and row y.
func (grid *matrix) drawAlignment(x, y int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			grid.setFunction(x+dx, y+dy, max(abs(dx), abs(dy)) != 1)
		}
	}
}

// alignmentPositions returns the rows, and columns, of the centres of
// the alignment patterns of a code of version.
func alignmentPositions(version int) []int {
	if version == 1 {
		return nil
	}
	count := alignmentCount(version)
	step := (version*8 + count*3 + 5) / (count*4 - 4) * 2
	positions := make([]int, count)
	positions[0] = 6
	for index, position := count-1, sideLength(version)-7; index > 0; index, position = index-1, position-step {
		positions[index] = position
	}
	return positions
}

// drawFormat draws both copies of the format information: the error
// correction level and mask, protected by a BCH code. It also draws the
// dark module that always sits beside the lower copy.
func (grid *matrix) drawFormat(level ErrorCorrection, mask int) {
	data := level.formatBits()<<3 | mask
	remainder := data
	for range 10 {
		remainder = remainder<<1 ^ (remainder>>9)*0x537
	}
	bits := (data<<10 | remainder) ^ 0x5412
	bit := func(index int) bool { return bits>>index&1 == 1 }

	for index := range 6 {
		grid.setFunction(8, index, bit(index))
	}
	grid.setFunction(8, 7, bit(6))
	grid.setFunction(8, 8, bit(7))
	grid.setFunction(7, 8, bit(8))
	for index := 9; index < 15; index++ {
		grid.setFunction(14-index, 8, bit(index))
	}

	for index := range 8 {
		grid.setFunction(grid.size-1-index, 8, bit(index))
	}
	for index := 8; index < 15; index++ {
		grid.setFunction(8, grid.size-15+index, bit(index))
	}
	grid.setFunction(8, grid.size-8, true)
}

// drawVersion draws both copies of the version information, which codes
// of version 7 and higher carry, protected by a BCH code.
func (grid *matrix) drawVersion(version int) {
	if version < 7 {
		return
	}
	remainder := version
	for range 12 {
		remainder = remainder<<1 ^ (remainder>>11)*0x1f25
	}
	bits := version<<12 | remainder
	for index := range 18 {
		dark := bits>>index&1 == 1
		across, down := grid.size-11+index%3, index/3
		grid.setFunction(across, down, dark)
		grid.setFunction(down, across, dark)
	}
}

// abs returns the absolute value of number.
func abs(number int) int {
	if number < 0 {
		return -number
	}
	return number
}
