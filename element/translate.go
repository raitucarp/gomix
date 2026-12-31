package element

import (
	"strings"

	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
)

// TranslateNode says every phrase in the tree under root in language: each
// Translation becomes plain text and each translated attribute takes the
// phrase's words, leaving no mark behind. A page does this as it renders.
func TranslateNode(root *html.Node, language i18n.Language) {
	var spans []*html.Node
	for node := range selfAndDescendants(root) {
		if node.Type != html.ElementNode {
			continue
		}
		kept := node.Attr[:0]
		var translated []html.Attribute
		for _, attribute := range node.Attr {
			if attribute.Key == phraseAttribute {
				spans = append(spans, node)
				kept = append(kept, attribute)
				continue
			}
			if name, found := strings.CutPrefix(attribute.Key, phraseAttributePrefix); found {
				if phrase, ok := i18n.Decode(attribute.Val); ok {
					translated = append(translated, html.Attribute{Key: name, Val: phrase.In(language)})
				}
				continue
			}
			kept = append(kept, attribute)
		}
		node.Attr = kept
		for _, attribute := range translated {
			setAttribute(node, attribute)
		}
	}
	for _, span := range spans {
		said := textOf(span)
		if phrase, ok := i18n.Decode(attributeOf(span, phraseAttribute)); ok {
			said = phrase.In(language)
		}
		text := &html.Node{Type: html.TextNode, Data: said}
		if span.Parent == nil {
			// The root itself: keep the span, holding the words.
			span.Attr = withoutAttribute(span.Attr, phraseAttribute)
			for child := span.FirstChild; child != nil; child = span.FirstChild {
				span.RemoveChild(child)
			}
			span.AppendChild(text)
			continue
		}
		span.Parent.InsertBefore(text, span)
		span.Parent.RemoveChild(span)
	}
}

// selfAndDescendants yields node and every node under it.
func selfAndDescendants(node *html.Node) func(func(*html.Node) bool) {
	return func(yield func(*html.Node) bool) {
		if !yield(node) {
			return
		}
		for descendant := range node.Descendants() {
			if !yield(descendant) {
				return
			}
		}
	}
}

// setAttribute sets an attribute on node, replacing one of the same name.
func setAttribute(node *html.Node, attribute html.Attribute) {
	for index := range node.Attr {
		if node.Attr[index].Key == attribute.Key {
			node.Attr[index].Val = attribute.Val
			return
		}
	}
	node.Attr = append(node.Attr, attribute)
}

// attributeOf is the value of node's attribute named key.
func attributeOf(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}

// withoutAttribute leaves out the attribute named key.
func withoutAttribute(attributes []html.Attribute, key string) []html.Attribute {
	kept := attributes[:0]
	for _, attribute := range attributes {
		if attribute.Key != key {
			kept = append(kept, attribute)
		}
	}
	return kept
}

// textOf is the text under node.
func textOf(node *html.Node) string {
	var out strings.Builder
	for descendant := range node.Descendants() {
		if descendant.Type == html.TextNode {
			out.WriteString(descendant.Data)
		}
	}
	return out.String()
}
