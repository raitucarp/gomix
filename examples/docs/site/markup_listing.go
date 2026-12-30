package site

import (
	"strings"

	"golang.org/x/net/html"
)

// longestShownValue is the longest attribute value a markup listing shows
// whole; longer ones, such as images held in data addresses, are cut.
const longestShownValue = 72

// MarkupListing shows the HTML an element renders, indented, as a
// highlighted listing.
func MarkupListing(element *HtmlElement) *HtmlElement {
	return codeListing(FormattedMarkup(element), HighlightLanguageHtml)
}

// FormattedMarkup renders an element as indented HTML: an element whose
// children are all text or phrasing stays on one line, others put each
// child on a line of its own.
func FormattedMarkup(element *HtmlElement) string {
	var builder strings.Builder
	writeNode(&builder, element.GetNode(), 0)
	return strings.TrimRight(builder.String(), "\n")
}

// writeNode writes a node and what it holds at a depth of indentation.
func writeNode(builder *strings.Builder, node *html.Node, depth int) {
	indent := strings.Repeat("  ", depth)
	switch node.Type {
	case html.TextNode:
		if text := strings.TrimSpace(node.Data); text != "" {
			builder.WriteString(indent + html.EscapeString(text) + "\n")
		}
		return
	case html.DocumentNode:
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			writeNode(builder, child, depth)
		}
		return
	case html.ElementNode:
	default:
		return
	}
	if node.FirstChild == nil || isInline(node) {
		line := inlineMarkup(node)
		if len(indent)+len(line) <= longestLine {
			builder.WriteString(indent + line + "\n")
			return
		}
		if voidTags[node.Data] {
			builder.WriteString(wrappedTag(node, indent) + "\n")
			return
		}
		if node.FirstChild == nil {
			builder.WriteString(wrappedTag(node, indent) + "</" + node.Data + ">\n")
			return
		}
	}
	builder.WriteString(wrappedTag(node, indent) + "\n")
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		writeNode(builder, child, depth+1)
	}
	builder.WriteString(indent + "</" + node.Data + ">\n")
}

// isInline reports whether every child of a node is text or an element
// that is itself inline, so the node fits on one line.
func isInline(node *html.Node) bool {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && (!phrasing[child.Data] || !isInline(child)) {
			return false
		}
	}
	return true
}

// inlineMarkup writes a node and everything in it on one line.
func inlineMarkup(node *html.Node) string {
	if node.Type == html.TextNode {
		return html.EscapeString(node.Data)
	}
	if node.Type != html.ElementNode {
		return ""
	}
	if voidTags[node.Data] {
		return openingTag(node)
	}
	var builder strings.Builder
	builder.WriteString(openingTag(node))
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		builder.WriteString(inlineMarkup(child))
	}
	builder.WriteString("</" + node.Data + ">")
	return builder.String()
}

// longestLine is the widest line a markup listing writes before it puts
// a tag's attributes on lines of their own.
const longestLine = 80

// wrappedTag writes a node's opening tag at an indentation, with each
// attribute on a line of its own when the tag is too wide for one.
func wrappedTag(node *html.Node, indent string) string {
	tag := openingTag(node)
	if len(indent)+len(tag) <= longestLine {
		return indent + tag
	}
	attributes := attributesOf(node)
	if len(attributes) < 2 {
		return indent + tag
	}
	return indent + "<" + node.Data + "\n" + indent + "  " + strings.Join(attributes, "\n"+indent+"  ") + ">"
}

// openingTag writes a node's tag and attributes, cutting long values and
// leaving out the attributes gomix adds for its own styles.
func openingTag(node *html.Node) string {
	attributes := attributesOf(node)
	if len(attributes) == 0 {
		return "<" + node.Data + ">"
	}
	return "<" + node.Data + " " + strings.Join(attributes, " ") + ">"
}

// attributesOf writes a node's attributes as name="value", cutting long
// values and leaving out the attributes gomix adds for its own styles.
func attributesOf(node *html.Node) []string {
	var attributes []string
	for _, attribute := range node.Attr {
		if attribute.Key == "data-classname" || strings.HasPrefix(attribute.Key, "data-style") {
			continue
		}
		value := attribute.Val
		if value == "" && booleanAttribute(attribute.Key) {
			attributes = append(attributes, attribute.Key)
			continue
		}
		if len(value) > longestShownValue {
			value = value[:longestShownValue] + "…"
		}
		attributes = append(attributes, attribute.Key+`="`+html.EscapeString(value)+`"`)
	}
	return attributes
}

// booleanAttribute reports whether an attribute is written without a value
// when it is on.
func booleanAttribute(name string) bool {
	switch name {
	case "allowfullscreen", "async", "autofocus", "autoplay", "checked", "controls", "default", "defer", "disabled", "hidden",
		"inert", "ismap", "itemscope", "loop", "multiple", "muted", "nomodule", "novalidate", "open", "playsinline", "popover",
		"readonly", "required", "reversed", "selected", "formnovalidate", "shadowrootclonable", "shadowrootdelegatesfocus", "shadowrootserializable":
		return true
	}
	return false
}

// phrasing are the tags a markup listing keeps on the line of their parent.
var phrasing = map[string]bool{
	"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true, "br": true, "cite": true, "code": true, "data": true, "dfn": true,
	"em": true, "i": true, "img": true, "input": true, "ins": true, "del": true, "kbd": true, "label": true, "mark": true, "meter": true,
	"output": true, "progress": true, "q": true, "rp": true, "rt": true, "ruby": true, "s": true, "samp": true, "small": true, "span": true,
	"strong": true, "sub": true, "sup": true, "time": true, "u": true, "var": true, "wbr": true, "button": true,
}

// voidTags have no closing tag.
var voidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true,
	"meta": true, "param": true, "source": true, "track": true, "wbr": true,
}
