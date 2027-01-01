package element

import (
	"strings"

	"github.com/raitucarp/gomix/i18n"
)

// AriaLabel names the element in words, when no text of the page does.
func (e *HtmlElement) AriaLabel(text string) *HtmlElement {
	return e.aria(ariaPropertyLabel, text)
}

// AriaLabelTranslation names the element in words, when no text of the page does: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaLabelTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyLabel, phrase)
}

// AriaDescription describes the element in words.
func (e *HtmlElement) AriaDescription(text string) *HtmlElement {
	return e.aria(ariaPropertyDescription, text)
}

// AriaDescriptionTranslation describes the element in words: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaDescriptionTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyDescription, phrase)
}

// AriaRoleDescription says what the element is, in words of the page, such as "slide".
func (e *HtmlElement) AriaRoleDescription(text string) *HtmlElement {
	return e.aria(ariaPropertyRoleDescription, text)
}

// AriaRoleDescriptionTranslation says what the element is, in words of the page, such as "slide": a phrase the page says in its own
// language.
func (e *HtmlElement) AriaRoleDescriptionTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyRoleDescription, phrase)
}

// AriaValueText says the value of a range in words.
func (e *HtmlElement) AriaValueText(text string) *HtmlElement {
	return e.aria(ariaPropertyValueText, text)
}

// AriaValueTextTranslation says the value of a range in words: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaValueTextTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyValueText, phrase)
}

// AriaPlaceholder gives a hint of what to type, while the value is empty.
func (e *HtmlElement) AriaPlaceholder(text string) *HtmlElement {
	return e.aria(ariaPropertyPlaceholder, text)
}

// AriaPlaceholderTranslation gives a hint of what to type, while the value is empty: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaPlaceholderTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyPlaceholder, phrase)
}

// AriaBrailleLabel gives the label a braille display shows.
func (e *HtmlElement) AriaBrailleLabel(text string) *HtmlElement {
	return e.aria(ariaPropertyBrailleLabel, text)
}

// AriaBrailleLabelTranslation gives the label a braille display shows: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaBrailleLabelTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyBrailleLabel, phrase)
}

// AriaBrailleRoleDescription gives the role a braille display shows.
func (e *HtmlElement) AriaBrailleRoleDescription(text string) *HtmlElement {
	return e.aria(ariaPropertyBrailleRoleDescription, text)
}

// AriaBrailleRoleDescriptionTranslation gives the role a braille display shows: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaBrailleRoleDescriptionTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyBrailleRoleDescription, phrase)
}

// AriaColumnIndexText says which column a cell is in, in words.
func (e *HtmlElement) AriaColumnIndexText(text string) *HtmlElement {
	return e.aria(ariaPropertyColumnIndexText, text)
}

// AriaColumnIndexTextTranslation says which column a cell is in, in words: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaColumnIndexTextTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyColumnIndexText, phrase)
}

// AriaRowIndexText says which row a cell or row is, in words.
func (e *HtmlElement) AriaRowIndexText(text string) *HtmlElement {
	return e.aria(ariaPropertyRowIndexText, text)
}

// AriaRowIndexTextTranslation says which row a cell or row is, in words: a phrase the page says in its own
// language.
func (e *HtmlElement) AriaRowIndexTextTranslation(phrase i18n.Phrase) *HtmlElement {
	return e.ariaTranslation(ariaPropertyRowIndexText, phrase)
}

// AriaKeyShortcuts gives the keys that activate or focus the element, each
// written as the keys pressed together joined by plus signs, such as
// "Control+K".
func (e *HtmlElement) AriaKeyShortcuts(shortcuts ...string) *HtmlElement {
	return e.aria(ariaPropertyKeyShortcuts, strings.Join(shortcuts, " "))
}
