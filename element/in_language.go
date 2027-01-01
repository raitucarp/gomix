package element

import "github.com/raitucarp/gomix/i18n"

// InLanguage marks the element as written in language: lang names it and
// dir follows its script, so screen readers pronounce it and a language
// written right to left runs that way. The phrases inside are said in
// language, whatever the page's own.
//
//gomix:noshortcuts
func (e *HtmlElement) InLanguage(language i18n.Language) *HtmlElement {
	e.AddAttribute("lang", string(language))
	e.AddAttribute("dir", string(language.Direction()))
	return e
}
