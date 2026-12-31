package highlight

import (
	"iter"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// block is a code block to highlight: a <pre> and the <code> in it.
type block struct {
	pre      *html.Node
	code     *html.Node
	language string
}

// blocksIn yields the code blocks under root that name a language and are
// not highlighted yet.
func blocksIn(root *html.Node) iter.Seq[block] {
	return func(yield func(block) bool) {
		var pres []*html.Node
		if root.Type == html.ElementNode && root.Data == "pre" {
			pres = append(pres, root)
		}
		for node := range root.Descendants() {
			if node.Type == html.ElementNode && node.Data == "pre" {
				pres = append(pres, node)
			}
		}
		// Highlighting replaces children, so collect the blocks first.
		for _, pre := range pres {
			if hasClass(pre, containerClass) {
				continue
			}
			code := onlyCodeChild(pre)
			if code == nil {
				continue
			}
			language := languageOf(code)
			if language == "" {
				language = languageOf(pre)
			}
			if language == "" {
				continue
			}
			if !yield(block{pre: pre, code: code, language: language}) {
				return
			}
		}
	}
}

// onlyCodeChild returns the <code> that is the one element inside pre,
// ignoring whitespace, or nil.
func onlyCodeChild(pre *html.Node) *html.Node {
	var code *html.Node
	for child := range pre.ChildNodes() {
		switch {
		case child.Type == html.ElementNode && child.Data == "code" && code == nil:
			code = child
		case child.Type == html.TextNode && strings.TrimSpace(child.Data) == "":
		default:
			return nil
		}
	}
	return code
}

// languageOf reads the language an element names: its data-language
// attribute, or a class of the form language-<name> or lang-<name>.
func languageOf(node *html.Node) string {
	if language := attribute(node, languageAttribute); language != "" {
		return language
	}
	for class := range strings.FieldsSeq(attribute(node, "class")) {
		for _, prefix := range []string{"language-", "lang-"} {
			if name, ok := strings.CutPrefix(class, prefix); ok && name != "" {
				return name
			}
		}
	}
	return ""
}

// attribute returns the value of an attribute of node, or "".
func attribute(node *html.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// hasAttribute reports whether node has an attribute, whatever its value.
func hasAttribute(node *html.Node, key string) bool {
	return slices.ContainsFunc(node.Attr, func(a html.Attribute) bool { return a.Key == key })
}

// hasClass reports whether node has a class.
func hasClass(node *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attribute(node, "class")), class)
}

// addClass adds a class to node.
func addClass(node *html.Node, class string) {
	for index, a := range node.Attr {
		if a.Key == "class" {
			node.Attr[index].Val = strings.TrimSpace(a.Val + " " + class)
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: "class", Val: class})
}
