package htmx

import "strings"

// quoted is a selector as htmx reads it among other words, in a trigger
// or a swap: in quotes when it holds a space or a comma, as
// 'closest form' does.
func quoted(selector Selector) string {
	if !strings.ContainsAny(string(selector), " ,") {
		return string(selector)
	}
	return "'" + string(selector) + "'"
}
