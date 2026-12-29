package qr_code

// drawCodewords draws codewords into the modules that are not function
// patterns, two columns at a time from the right, going up and down in
// turn, skipping the vertical timing pattern.
func (grid *matrix) drawCodewords(codewords []byte) {
	index := 0
	for right := grid.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		upward := (right+1)&2 == 0
		for step := range grid.size {
			row := step
			if upward {
				row = grid.size - 1 - step
			}
			for column := right; column > right-2; column-- {
				if grid.function[row][column] || index >= len(codewords)*8 {
					continue
				}
				grid.dark[row][column] = codewords[index/8]>>(7-index%8)&1 == 1
				index++
			}
		}
	}
}
