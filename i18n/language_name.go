package i18n

import "golang.org/x/text/language/display"

// Name is the language's name in itself, as the Unicode CLDR writes it and
// a language picker shows it: Deutsch, 日本語, Indonesia. Where the CLDR has
// no such name, it is the English one, and failing that the tag.
func (language Language) Name() string {
	tag := language.tag()
	if name := display.Self.Name(tag); name != "" {
		return name
	}
	if name := display.English.Tags().Name(tag); name != "" {
		return name
	}
	return string(language)
}
