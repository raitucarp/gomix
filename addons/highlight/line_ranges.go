package highlight

import (
	"strconv"
	"strings"
)

// parseLineRanges reads a list of line numbers and ranges, such as
// "3,5-7", into the set of lines it names. It skips what it cannot read.
func parseLineRanges(list string) map[int]bool {
	lines := map[int]bool{}
	for item := range strings.SplitSeq(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		first, last, isRange := strings.Cut(item, "-")
		start, err := strconv.Atoi(strings.TrimSpace(first))
		if err != nil {
			continue
		}
		end := start
		if isRange {
			if end, err = strconv.Atoi(strings.TrimSpace(last)); err != nil {
				continue
			}
		}
		for line := start; line <= end; line++ {
			lines[line] = true
		}
	}
	return lines
}
