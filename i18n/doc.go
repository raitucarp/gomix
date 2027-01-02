// Package i18n holds what an app says in each language it speaks: its
// languages, with their names, writing direction and plural rules, and
// catalogs of messages read from one JSON file per language. What it knows
// of languages comes from the Unicode CLDR, so any BCP 47 tag works: names
// and writing directions through golang.org/x/text, and plural rules
// generated from the CLDR's own release into plural_rules.go.
//
// A catalog's messages are typed Go: the gomix messages command reads the
// source language's file and writes one method per message, so a page
// asks for Messages.PageOf(2, 9) rather than a key, and a misspelt
// message or a missing argument fails to compile. A method returns a
// Phrase, which says itself in any language the catalog has, falling back
// as the CLDR does, from es-MX to es-419 to es, then to the source
// language.
//
//	{
//	  "Close": "Close",
//	  "PageOf": "Page {page:number} of {total:number}",
//	  "FilesChosen": {"one": "{count:number} file chosen", "other": "{count:number} files chosen"}
//	}
//
// A placeholder is {name} for text or {name:number} for a whole number;
// write a brace as {{ or }}. A message whose value is an object has a
// form per plural category, chosen by its number named count, or by its
// only number. Every file has the same messages with the same
// placeholders, which the catalog checks as it loads.
//
// The package knows nothing of the web; the element and page layers turn
// phrases into text in the language of the page.
package i18n

//go:generate go run ./internal/pluralgenerator

//gomix:alias Language
