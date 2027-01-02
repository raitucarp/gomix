package generatedname

import "strings"

// Hashable returns what a hash of text reads, so the hash is the same
// whatever order pages render in: text with each name swapped for the
// order it first comes in text. names lists each of those names once, in
// that order, each led by a hyphen, for the end of what the hash names:
// texts alike but for their names are then told apart, and the page
// numbers names there as it does everywhere else. Both are text as it is,
// and names empty, when text holds no name.
func Hashable(text string) (hashed string, names string) {
	var order []int64
	hashed = rewrite(text, func(result *strings.Builder, number int64) {
		place := 0
		for index, seen := range order {
			if seen == number {
				place = index + 1
			}
		}
		if place == 0 {
			order = append(order, number)
			place = len(order)
		}
		result.WriteString(marker + "#")
		writeNumber(result, int64(place))
	})
	var written strings.Builder
	for _, number := range order {
		written.WriteByte('-')
		written.WriteString(placeholder(number))
	}
	return hashed, written.String()
}
