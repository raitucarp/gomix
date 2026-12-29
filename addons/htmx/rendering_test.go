package htmx

import "strings"

// containsWord reports whether an attribute name appears in rendered
// HTML, followed by the end of the attribute or tag.
func containsWord(rendered string, attribute string) bool {
	for _, ending := range []string{" ", ">", "=", "/"} {
		if strings.Contains(rendered, " "+attribute+ending) {
			return true
		}
	}
	return false
}
