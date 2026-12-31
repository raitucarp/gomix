package site

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// pageHeading is a heading of a page, for its table of contents.
type pageHeading struct {
	id    string
	text  string
	level int
}

// headingsOf gives every second- and third-level heading under article
// an id, keeping any it has, and returns them in page order. Headings in a
// tab panel, such as those of an example's preview, belong to the example
// rather than to the page, so they are left out.
func headingsOf(article *HtmlElement) []pageHeading {
	var found []pageHeading
	used := map[string]int{}
	for node := range article.GetNode().Descendants() {
		if node.Type != html.ElementNode || (node.Data != "h2" && node.Data != "h3") || insideTabPanel(node) {
			continue
		}
		text := strings.TrimSpace(textUnder(node))
		if text == "" {
			continue
		}
		id := attributeOf(node, "id")
		if id == "" {
			id = anchorOf(text)
			used[id]++
			if used[id] > 1 {
				id += "-" + strconv.Itoa(used[id])
			}
			node.Attr = append(node.Attr, html.Attribute{Key: "id", Val: id})
		}
		level := 2
		if node.Data == "h3" {
			level = 3
		}
		found = append(found, pageHeading{id: id, text: text, level: level})
	}
	return found
}

// insideTabPanel says whether a node sits in a tab panel.
func insideTabPanel(node *html.Node) bool {
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if attributeOf(ancestor, "role") == "tabpanel" {
			return true
		}
	}
	return false
}

// anchorOf turns a heading's text into an id: "Sizes and colours" becomes
// "sizes-and-colours".
func anchorOf(text string) string {
	var id strings.Builder
	dash := false
	for _, letter := range strings.ToLower(text) {
		switch {
		case letter >= 'a' && letter <= 'z', letter >= '0' && letter <= '9':
			if dash && id.Len() > 0 {
				id.WriteByte('-')
			}
			id.WriteRune(letter)
			dash = false
		default:
			dash = true
		}
	}
	if id.Len() == 0 {
		return "section"
	}
	return id.String()
}

// textUnder returns the text under node.
func textUnder(node *html.Node) string {
	var text strings.Builder
	for descendant := range node.Descendants() {
		if descendant.Type == html.TextNode {
			text.WriteString(descendant.Data)
		}
	}
	return text.String()
}

// attributeOf returns the value of an attribute of node, or "".
func attributeOf(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}
