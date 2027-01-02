package gomix

import (
	"context"
	"net/http"
	"slices"

	"golang.org/x/net/html"
)

// documentRewrite changes the markup of a page or fragment for the request
// it answers, after the components have drawn it and before it is
// written: the forgery check adds its token to each form, and the
// security policy its nonce to each script and style.
type documentRewrite func(root *html.Node)

// documentRewritesKey keeps a request's rewrites in its context.
type documentRewritesKey struct{}

// withDocumentRewrite is request with rewrite among the changes its page
// or fragment takes.
func withDocumentRewrite(request *http.Request, rewrite documentRewrite) *http.Request {
	rewrites, _ := request.Context().Value(documentRewritesKey{}).([]documentRewrite)
	rewrites = append(rewrites[:len(rewrites):len(rewrites)], rewrite)
	return request.WithContext(context.WithValue(request.Context(), documentRewritesKey{}, rewrites))
}

// rewriteDocument makes the request's changes to the markup under root.
func rewriteDocument(request *http.Request, root *html.Node) {
	if request == nil {
		return
	}
	rewrites, _ := request.Context().Value(documentRewritesKey{}).([]documentRewrite)
	for _, rewrite := range rewrites {
		rewrite(root)
	}
}

// setNodeAttribute gives node's attribute key value, in place of the one
// it has.
func setNodeAttribute(node *html.Node, key string, value string) {
	for index, attribute := range node.Attr {
		if attribute.Key == key {
			node.Attr[index].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}

// removeNodeAttribute takes node's attribute key away, if it has one.
func removeNodeAttribute(node *html.Node, key string) {
	node.Attr = slices.DeleteFunc(node.Attr, func(attribute html.Attribute) bool {
		return attribute.Key == key
	})
}
