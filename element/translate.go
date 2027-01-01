package element

import (
	"strings"

	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
)

// TranslateNode says every phrase in the tree under root in language: each
// Translation becomes plain text, each translated attribute takes the
// phrase's words and each template attribute the template in language,
// leaving no mark behind. A part of the tree marked with another lang is
// said in that language, as a script reading the closest lang would.
// Localizers run first, so what they render is said as well. A page does
// this as it renders.
func TranslateNode(root *html.Node, language i18n.Language) {
	localize(root, language)
	var spans []*html.Node
	for node := range selfAndDescendants(root) {
		if node.Type != html.ElementNode {
			continue
		}
		kept := node.Attr[:0]
		var translated []html.Attribute
		said := languageAt(node, language)
		for _, attribute := range node.Attr {
			if attribute.Key == phraseAttribute {
				spans = append(spans, node)
				kept = append(kept, attribute)
				continue
			}
			if name, found := strings.CutPrefix(attribute.Key, phraseAttributePrefix); found {
				if phrase, ok := i18n.Decode(attribute.Val); ok {
					translated = append(translated, html.Attribute{Key: name, Val: phrase.In(said)})
				}
				continue
			}
			if name, found := strings.CutPrefix(attribute.Key, templateAttributePrefix); found {
				if template, ok := i18n.DecodeTemplate(attribute.Val); ok {
					translated = append(translated, html.Attribute{Key: name, Val: template.In(said)})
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
			said = phrase.In(languageAt(span, language))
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

// languageAt is the language of node's closest lang, or the page's
// language where none names one gomix can read.
func languageAt(node *html.Node, page i18n.Language) i18n.Language {
	for ; node != nil; node = node.Parent {
		if node.Type != html.ElementNode {
			continue
		}
		for _, attribute := range node.Attr {
			if attribute.Key != "lang" {
				continue
			}
			if language, err := i18n.Parse(attribute.Val); err == nil {
				return language
			}
		}
	}
	return page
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
