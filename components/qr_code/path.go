package qr_code

import (
	"strconv"
	"strings"
)

// pathData returns SVG path data that draws the dark modules of grid,
// each run of dark modules in a row as one rectangle, offset by margin
// modules.
func pathData(grid *matrix, margin int) string {
	var data strings.Builder
	for y := range grid.size {
		for x := 0; x < grid.size; x++ {
			if !grid.dark[y][x] {
				continue
			}
			start := x
			for x+1 < grid.size && grid.dark[y][x+1] {
				x++
			}
			length := strconv.Itoa(x - start + 1)
			data.WriteString("M" + strconv.Itoa(start+margin) + " " + strconv.Itoa(y+margin))
			data.WriteString("h" + length + "v1h-" + length + "z")
		}
	}
	return data.String()
}
