package qr_code

// The penalties of the four rules that score how hard a masked code is to
// read.
const (
	runPenalty     = 3
	blockPenalty   = 3
	finderPenalty  = 40
	balancePenalty = 10
)

// finderLike is the run of modules, dark as true, that looks like part of
// a finder pattern, with four light modules after it.
var finderLike = []bool{true, false, true, true, true, false, true, false, false, false, false}

// penalty scores the grid: lower is easier to read.
func (grid *matrix) penalty() int {
	score := 0
	dark := 0
	for first := range grid.size {
		score += grid.linePenalty(func(index int) bool { return grid.dark[first][index] })
		score += grid.linePenalty(func(index int) bool { return grid.dark[index][first] })
		for second := range grid.size {
			if grid.dark[first][second] {
				dark++
			}
			if first+1 < grid.size && second+1 < grid.size {
				colour := grid.dark[first][second]
				if grid.dark[first][second+1] == colour && grid.dark[first+1][second] == colour && grid.dark[first+1][second+1] == colour {
					score += blockPenalty
				}
			}
		}
	}
	total := grid.size * grid.size
	deviation := abs(dark*100/total - 50)
	return score + deviation/5*balancePenalty
}

// linePenalty scores one row or column, read through module: runs of five
// or more modules of one colour, and patterns like a finder's.
func (grid *matrix) linePenalty(module func(index int) bool) int {
	score := 0
	run := 1
	for index := 1; index <= grid.size; index++ {
		if index < grid.size && module(index) == module(index-1) {
			run++
			continue
		}
		if run >= 5 {
			score += runPenalty + run - 5
		}
		run = 1
	}
	for start := 0; start+len(finderLike) <= grid.size; start++ {
		forward, backward := true, true
		for offset, wanted := range finderLike {
			forward = forward && module(start+offset) == wanted
			backward = backward && module(start+len(finderLike)-1-offset) == wanted
		}
		if forward {
			score += finderPenalty
		}
		if backward {
			score += finderPenalty
		}
	}
	return score
}
