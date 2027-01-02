package ui

import "golang.org/x/net/html"

// attr returns the value of the attribute key of n, or "" when n has none.
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val
		}
	}
	return ""
}
