package element

import (
	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// The attributes that carry a phrase through a page until the page says
// it in its language. A phrase in text waits in a span marked with
// phraseAttribute; one in an attribute waits in a companion attribute,
// named phraseAttributePrefix and the attribute's name. Both already hold
// the phrase in its source language, so a tree rendered outside a page
// still reads well.
const (
	phraseAttribute       = "data-gomix-phrase"
	phraseAttributePrefix = "data-gomix-phrase-"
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

// AriaTranslation sets an aria-* attribute, such as aria-label, to a
// phrase, which the page says in its own language.
func (e *HtmlElement) AriaTranslation(aria string, phrase i18n.Phrase) *HtmlElement {
	return e.AttributeTranslation("aria-"+aria, phrase)
}

// TitleTranslation sets the title, the tooltip, to a phrase, which the
// page says in its own language.
func (e *HtmlElement) TitleTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.AttributeTranslation("title", phrase)
}
