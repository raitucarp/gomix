package element

import (
	"slices"
	"strings"

	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// The attributes that carry a phrase through a page until the page says
// it in its language. A phrase in text waits in a span marked with
// phraseAttribute; one in an attribute waits in a companion attribute,
// named phraseAttributePrefix and the attribute's name. Both already hold
// the phrase in its source language, so a tree rendered outside a page
// still reads well. A template waits the same way, in a companion
// attribute named templateAttributePrefix and the attribute's name.
const (
	phraseAttribute         = "data-gomix-phrase"
	phraseAttributePrefix   = "data-gomix-phrase-"
	templateAttributePrefix = "data-gomix-template-"
)

// Translation is text that a page says in its own language: a phrase from
// a catalog, such as one the gomix messages command generates.
//
//	Button(Translation(Messages.Close()))
func Translation(phrase i18n.Phrase) *HtmlElement {
	text := &html.Node{Type: html.TextNode, Data: phrase.String()}
	marked := &html.Node{
		Type:     html.ElementNode,
		Data:     "span",
		DataAtom: atom.Span,
		Attr:     []html.Attribute{{Key: phraseAttribute, Val: phrase.Encode()}},
	}
	marked.AppendChild(text)
	return &HtmlElement{node: marked}
}

// AttributeTranslation sets an attribute to a phrase, which the page says
// in its own language.
func (e *HtmlElement) AttributeTranslation(name string, phrase i18n.Phrase) *HtmlElement {
	e.AddAttribute(name, phrase.String())
	e.AddAttribute(phraseAttributePrefix+name, phrase.Encode())
	return e
}

// ariaTranslation sets an aria-* attribute, such as aria-label, to a
// phrase, which the page says in its own language.
func (e *HtmlElement) ariaTranslation(property ariaProperty, phrase i18n.Phrase) *HtmlElement {
	return e.AttributeTranslation("aria-"+string(property), phrase)
}

// TitleTranslation sets the title, the tooltip, to a phrase, which the
// page says in its own language.
func (e *HtmlElement) TitleTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.AttributeTranslation("title", phrase)
}

// TemplateTranslation sets an attribute to a template, a message a script
// finishes in the browser: the page writes it in its own language, with
// the placeholders left in.
func (e *HtmlElement) TemplateTranslation(name string, template i18n.Template) *HtmlElement {
	e.AddAttribute(name, template.String())
	e.AddAttribute(templateAttributePrefix+name, template.Encode())
	return e
}

// withoutTranslation leaves out a phrase or template waiting for the
// attribute named key, so a value set on it later stays: a component's
// own label replaces its default, said in the page's language.
func withoutTranslation(attributes []html.Attribute, key string) []html.Attribute {
	if strings.HasPrefix(key, phraseAttribute) || strings.HasPrefix(key, templateAttributePrefix) {
		return attributes
	}
	return slices.DeleteFunc(attributes, func(attribute html.Attribute) bool {
		return attribute.Key == phraseAttributePrefix+key || attribute.Key == templateAttributePrefix+key
	})
}
