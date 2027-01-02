package element

import (
	"bytes"
	"slices"

	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/internal/generatedname"
	"golang.org/x/net/html"
)

// RenderIn renders the element with its phrases said in language, as a
// page in that language would, leaving the element itself as it was: for
// markup sent outside a page, such as an email, or checked in a test. The
// names it declares are numbered in the order they come in it.
func (e *HtmlElement) RenderIn(language i18n.Language) string {
	copied := copyTree(e.node)
	TranslateNode(copied, language)
	var buffer bytes.Buffer
	html.Render(&buffer, copied)
	return generatedname.StartDocument().Rewrite(buffer.String())
}

// copyTree copies node and everything under it, detached from its parent.
func copyTree(node *html.Node) *html.Node {
	copied := &html.Node{
		Type: node.Type, DataAtom: node.DataAtom, Data: node.Data,
		Namespace: node.Namespace, Attr: slices.Clone(node.Attr),
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		copied.AppendChild(copyTree(child))
	}
	return copied
}
