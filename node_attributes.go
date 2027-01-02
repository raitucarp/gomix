package gomix

import (
	"strings"

	"golang.org/x/net/html"
)

// attributeOf is the value of node's attribute key, or "" when it has none.
func attributeOf(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key && attribute.Namespace == "" {
			return attribute.Val
		}
	}
	return ""
}

// removeAttribute removes node's attribute key.
func removeAttribute(node *html.Node, key string) {
	kept := node.Attr[:0]
	for _, attribute := range node.Attr {
		if attribute.Key != key || attribute.Namespace != "" {
			kept = append(kept, attribute)
		}
	}
	node.Attr = kept
}

// hasClassWithPrefix reports whether one of node's classes starts with
// prefix.
func hasClassWithPrefix(node *html.Node, prefix string) bool {
	for class := range strings.FieldsSeq(attributeOf(node, "class")) {
		if strings.HasPrefix(class, prefix) {
			return true
		}
	}
	return false
}

// blank reports whether text is only white space.
func blank(text string) bool {
	return strings.TrimSpace(text) == ""
}
