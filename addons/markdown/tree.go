package markdown

import (
	"strings"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// treeConverter turns the parsed HTML of rendered Markdown into gomix
// elements: registered tags into their components, and fenced code blocks
// into what CodeBlocks renders.
type treeConverter struct {
	settings settings
}

// convert converts a node and everything inside it, children first, and
// returns the node that takes its place.
func (tree treeConverter) convert(node *html.Node) *html.Node {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		if replacement := tree.convert(child); replacement != child {
			node.InsertBefore(replacement, child)
			node.RemoveChild(child)
		}
		child = next
	}
	if node.Type != html.ElementNode {
		return node
	}
	if tree.settings.codeBlocks != nil {
		if language, source, isCodeBlock := codeBlockOf(node); isCodeBlock {
			return detached(tree.settings.codeBlocks(language, source).Element().GetNode())
		}
	}
	if tag, registered := tree.settings.tags[node.Data]; registered {
		var children []*element.HtmlElement
		for child := node.FirstChild; child != nil; {
			next := child.NextSibling
			node.RemoveChild(child)
			children = append(children, element.CreateElementByNode(child))
			child = next
		}
		return detached(tag.make(node.Attr, children, tree.settings.allowHTML).GetNode())
	}
	return node
}

// detached takes a node out of any parent, so it can be put elsewhere.
func detached(node *html.Node) *html.Node {
	if node.Parent != nil {
		node.Parent.RemoveChild(node)
	}
	return node
}

// codeBlockOf reads a fenced code block, a <pre> holding only a <code>:
// its language, from a class such as language-go, and its source.
func codeBlockOf(node *html.Node) (language string, source string, isCodeBlock bool) {
	if node.Data != "pre" || node.FirstChild == nil || node.FirstChild != node.LastChild {
		return "", "", false
	}
	code := node.FirstChild
	if code.Type != html.ElementNode || code.Data != "code" {
		return "", "", false
	}
	for _, attribute := range code.Attr {
		if attribute.Key == "class" {
			for _, class := range strings.Fields(attribute.Val) {
				if name, found := strings.CutPrefix(class, "language-"); found {
					language = name
				}
			}
		}
	}
	return language, strings.TrimSuffix(textOf(code), "\n"), true
}

// textOf is the text inside a node.
func textOf(node *html.Node) string {
	if node.Type == html.TextNode {
		return node.Data
	}
	var text strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		text.WriteString(textOf(child))
	}
	return text.String()
}
