package highlight

import (
	"iter"
	"strings"

	"github.com/alecthomas/chroma/v3"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// highlightBlock replaces the text of a block with a span per line and a
// span per token, and yields the token types it used. A token that looks
// like plain text in both styles stays plain text in its line, with no span.
func highlightBlock(b block, chosen settings, plain *plainTokens) iter.Seq[chroma.TokenType] {
	lines := tokenize(textOf(b.code), b.language)
	marked := parseLineRanges(attribute(b.pre, highlightLinesAttribute) + "," + attribute(b.code, highlightLinesAttribute))

	addClass(b.pre, containerClass)
	if chosen.lineNumbers && !hasAttribute(b.pre, lineNumbersAttribute) {
		b.pre.Attr = append(b.pre.Attr, html.Attribute{Key: lineNumbersAttribute})
	}
	if chosen.transparentBackground && !hasAttribute(b.pre, transparentAttribute) {
		b.pre.Attr = append(b.pre.Attr, html.Attribute{Key: transparentAttribute})
	}
	if hasAttribute(b.code, lineNumbersAttribute) && !hasAttribute(b.pre, lineNumbersAttribute) {
		b.pre.Attr = append(b.pre.Attr, html.Attribute{Key: lineNumbersAttribute})
	}

	for child := b.code.FirstChild; child != nil; child = b.code.FirstChild {
		b.code.RemoveChild(child)
	}
	used := map[chroma.TokenType]bool{}
	wraps := hasAttribute(b.pre, wrapAttribute)
	emphasized := map[string]bool{}
	for word := range strings.FieldsSeq(attribute(b.pre, emphasizeAttribute)) {
		emphasized[word] = true
	}
	for index, line := range lines {
		lineSpan := span(lineClass)
		if wraps {
			markIndent(lineSpan, line)
		}
		if marked[index+1] {
			lineSpan.Attr = append(lineSpan.Attr, html.Attribute{Key: highlightedAttribute})
		}
		for _, s := range line {
			text := &html.Node{Type: html.TextNode, Data: s.text}
			if emphasized[s.text] {
				// Only the first token of each word.
				delete(emphasized, s.text)
				text = emphasis(text)
			}
			if plain.plain(s.tokenType) {
				lineSpan.AppendChild(text)
				continue
			}
			used[s.tokenType] = true
			token := span(tokenClass(s.tokenType))
			token.AppendChild(text)
			lineSpan.AppendChild(token)
		}
		// Each line ends with a newline, so copied code keeps its lines.
		lineSpan.AppendChild(&html.Node{Type: html.TextNode, Data: "\n"})
		b.code.AppendChild(lineSpan)
	}
	return func(yield func(chroma.TokenType) bool) {
		for tokenType := range used {
			if !yield(tokenType) {
				return
			}
		}
	}
}

// emphasis sets text in a <strong> with the emphasis class.
func emphasis(text *html.Node) *html.Node {
	strong := &html.Node{
		Type:     html.ElementNode,
		Data:     "strong",
		DataAtom: atom.Strong,
		Attr:     []html.Attribute{{Key: "class", Val: emphasisClass}},
	}
	strong.AppendChild(text)
	return strong
}

// span makes a <span> with a class.
func span(class string) *html.Node {
	return &html.Node{
		Type:     html.ElementNode,
		Data:     "span",
		DataAtom: atom.Span,
		Attr:     []html.Attribute{{Key: "class", Val: class}},
	}
}

// textOf returns the text under node.
func textOf(node *html.Node) string {
	var out strings.Builder
	for descendant := range node.Descendants() {
		if descendant.Type == html.TextNode {
			out.WriteString(descendant.Data)
		}
	}
	return out.String()
}
