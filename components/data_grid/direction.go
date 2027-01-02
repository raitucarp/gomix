package data_grid

import "github.com/raitucarp/gomix/components/table"

// Direction is the order the rows are sorted in.
type Direction string

const (
	// Ascending sorts from the smallest, earliest or first in the
	// alphabet.
	Ascending Direction = "ascending"
	// Descending sorts from the largest, latest or last in the alphabet.
	Descending Direction = "descending"
)

// reversed is the other direction.
func (direction Direction) reversed() Direction {
	if direction == Ascending {
		return Descending
	}
	return Ascending
}

// sort is the direction as a column header announces it.
func (direction Direction) sort() table.Sort {
	if direction == Descending {
		return table.SortDescending
	}
	return table.SortAscending
}

// parseDirection reads a direction, ascending unless it says descending.
func parseDirection(text string) Direction {
	if Direction(text) == Descending {
		return Descending
	}
	return Ascending
}
