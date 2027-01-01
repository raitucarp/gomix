package todo

import (
	"strings"
	"unicode/utf8"
)

// checkTitle trims a new task's title and says what is wrong with it, or
// nothing when it is fine.
func checkTitle(title string) (string, string) {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return title, "Write what there is to do."
	case utf8.RuneCountInString(title) > longestTitle:
		return title, "Keep it shorter: split a long task in two."
	}
	return title, ""
}
