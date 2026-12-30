package components

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// inheritAttributes gives child the attributes of the fragment it replaces.
// Classes and inline styles add to the child's own, so a class generated for
// the fragment's styles still applies; any other attribute the child already
// has keeps the child's value.
func inheritAttributes(child *html.Node, attributes []html.Attribute) {
	for _, attribute := range attributes {
		index := slices.IndexFunc(child.Attr, func(own html.Attribute) bool {
			return own.Namespace == attribute.Namespace && own.Key == attribute.Key
		})
		switch {
		case index == -1:
			child.Attr = append(child.Attr, attribute)
		case attribute.Namespace != "":
		case attribute.Key == "class":
			child.Attr[index].Val = joinNonEmpty(" ", child.Attr[index].Val, attribute.Val)
		case attribute.Key == "style":
			own := strings.TrimRight(strings.TrimSpace(child.Attr[index].Val), ";")
			child.Attr[index].Val = joinNonEmpty(";", own, attribute.Val)
		}
	}
}

// joinNonEmpty joins the values that are not blank with separator.
func joinNonEmpty(separator string, values ...string) string {
	kept := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			kept = append(kept, value)
		}
	}
	return strings.Join(kept, separator)
}
