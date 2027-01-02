package icons

import "golang.org/x/net/html"

// copyNode copies an icon's node and everything under it, without its
// parent and siblings, so each drawing of a prepared icon has a tree of
// its own: a node belongs to one tree at a time.
func copyNode(node *html.Node) *html.Node {
	if node == nil {
		return nil
	}
	copied := &html.Node{
		Type:      node.Type,
		DataAtom:  node.DataAtom,
		Data:      node.Data,
		Namespace: node.Namespace,
		Attr:      append([]html.Attribute{}, node.Attr...),
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		copied.AppendChild(copyNode(child))
	}
	return copied
}
