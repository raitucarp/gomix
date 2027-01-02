package dateinput

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// wording is what names a date input, its label or its accessible name:
// the app's own text, or a phrase the page says in its own language.
type wording struct {
	text       string
	phrase     i18n.Phrase
	translated bool
}

// textWording is the app's own text.
func textWording(text string) wording { return wording{text: text} }

// phraseWording is a phrase the page says in its language.
func phraseWording(phrase i18n.Phrase) wording {
	return wording{phrase: phrase, translated: true}
}

// empty reports whether there is nothing to say.
func (words wording) empty() bool { return !words.translated && words.text == "" }

// content is the wording as the text of an element.
func (words wording) content() *element.HtmlElement {
	if words.translated {
		return element.Translation(words.phrase)
	}
	return element.Text(words.text)
}

// nameOf names target with the wording for assistive technology.
func (words wording) nameOf(target *element.HtmlElement) {
	if words.translated {
		target.AriaLabelTranslation(words.phrase)
		return
	}
	target.AriaLabel(words.text)
}

// savedWording is a wording as a localizer keeps it: the text, or the
// phrase encoded.
type savedWording struct {
	Text   string `json:"text,omitempty"`
	Phrase string `json:"phrase,omitempty"`
}

// saved is the wording as a localizer keeps it, or nil when empty.
func (words wording) saved() *savedWording {
	switch {
	case words.translated:
		return &savedWording{Phrase: words.phrase.Encode()}
	case words.text != "":
		return &savedWording{Text: words.text}
	}
	return nil
}

// restored is the wording a localizer kept.
func (saved *savedWording) restored() wording {
	if saved == nil {
		return wording{}
	}
	if saved.Phrase != "" {
		if phrase, found := i18n.Decode(saved.Phrase); found {
			return phraseWording(phrase)
		}
	}
	return textWording(saved.Text)
}
