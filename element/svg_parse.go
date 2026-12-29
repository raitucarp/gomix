package element

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// parseSvgQuickly builds the tree of a standalone SVG document, such as an
// icon file, straight from the HTML tokenizer. It follows the rules the
// full HTML parser applies inside an svg element, and skips everything
// else the full parser does, which is most of its cost.
//
// It reports false when the source needs more than those rules: a tag
// before or after the svg element, a tag inside title, desc or
// foreignObject (which hold HTML), or an end tag that closes nothing.
// The caller then parses the source in full.
func parseSvgQuickly(source string) (*html.Node, bool) {
	tokenizer := html.NewTokenizer(strings.NewReader(source))
	var root *html.Node
	var open []*html.Node
	for {
		tokenizer.AllowCDATA(len(open) > 0)
		tokenizer.Next()
		token := tokenizer.Token()
		if token.Type == html.ErrorToken {
			return root, root != nil
		}
		if len(open) == 0 {
			switch token.Type {
			case html.StartTagToken, html.SelfClosingTagToken:
				if root != nil || token.DataAtom != atom.Svg {
					return nil, false
				}
				root = svgNode(token)
				if token.Type == html.StartTagToken {
					open = append(open, root)
				}
			case html.EndTagToken:
				return nil, false
			}
			// Text, comments and doctypes around the svg element are
			// not part of it.
			continue
		}
		current := open[len(open)-1]
		holdsHtml := isHtmlIntegrationPoint(current)
		switch token.Type {
		case html.TextToken:
			if holdsHtml {
				appendText(current, strings.ReplaceAll(token.Data, "\x00", ""))
			} else {
				appendText(current, strings.ReplaceAll(token.Data, "\x00", "\ufffd"))
			}
		case html.CommentToken:
			current.AppendChild(&html.Node{Type: html.CommentNode, Data: token.Data})
		case html.StartTagToken, html.SelfClosingTagToken:
			if holdsHtml {
				return nil, false
			}
			if name, renamed := svgTagNames[token.Data]; renamed {
				token.Data = name
				token.DataAtom = atom.Lookup([]byte(name))
			}
			child := svgNode(token)
			current.AppendChild(child)
			// An SVG title or style holds markup, not raw text.
			tokenizer.NextIsNotRawText()
			if token.Type == html.StartTagToken {
				open = append(open, child)
			}
		case html.EndTagToken:
			closed := false
			for index := len(open) - 1; index >= 0; index-- {
				if strings.EqualFold(open[index].Data, token.Data) {
					open = open[:index]
					closed = true
					break
				}
			}
			if !closed {
				return nil, false
			}
		}
	}
}

// svgNode makes an element in the SVG namespace from a tag, naming its
// attributes as the HTML parser does.
func svgNode(token html.Token) *html.Node {
	for index, attribute := range token.Attr {
		if name, renamed := svgAttributeNames[attribute.Key]; renamed {
			attribute.Key = name
		}
		if namespacedAttributes[attribute.Key] {
			namespace, name, _ := strings.Cut(attribute.Key, ":")
			attribute.Namespace, attribute.Key = namespace, name
		}
		token.Attr[index] = attribute
	}
	return &html.Node{
		Type:      html.ElementNode,
		DataAtom:  token.DataAtom,
		Data:      token.Data,
		Namespace: "svg",
		Attr:      token.Attr,
	}
}

// isHtmlIntegrationPoint reports whether an SVG element holds HTML.
func isHtmlIntegrationPoint(node *html.Node) bool {
	switch node.Data {
	case "desc", "foreignObject", "title":
		return true
	}
	return false
}

// appendText adds text to a node, joining it to text just before it.
func appendText(parent *html.Node, text string) {
	if text == "" {
		return
	}
	if last := parent.LastChild; last != nil && last.Type == html.TextNode {
		last.Data += text
		return
	}
	parent.AppendChild(&html.Node{Type: html.TextNode, Data: text})
}
