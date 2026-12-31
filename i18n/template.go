package i18n

import "encoding/json"

// Template is a message whose values a browser fills in, such as "3 files
// chosen" said by a script once files are dropped. A page writes it in its
// own language with the placeholders left in, and the browser picks the
// plural form and fills in the values. The methods the gomix messages
// command writes return them from Templates.
type Template struct {
	catalog *Catalog
	key     string
}

// Template makes the template of a message of the catalog, as the methods
// the gomix messages command writes do.
func (catalog *Catalog) Template(key string) Template {
	return Template{catalog: catalog, key: key}
}

// unfinishedMessage is a template in one language, as a browser reads it:
// the number that picks the form, and each form with {name} placeholders.
type unfinishedMessage struct {
	Selector string                    `json:"selector,omitempty"`
	Forms    map[PluralCategory]string `json:"forms"`
}

// In writes the template in a language, as JSON a browser reads: the forms
// of the message, with the number that picks among them.
//
//	{"selector":"count","forms":{"one":"{count} file chosen","other":"{count} files chosen"}}
func (template Template) In(language Language) string {
	unfinished := unfinishedMessage{Forms: map[PluralCategory]string{}}
	if template.catalog != nil {
		if written, found := template.catalog.find(language, template.key); found {
			if written.forms == nil {
				unfinished.Forms[PluralOther] = written.text.unfinished()
			}
			for category, parts := range written.forms {
				unfinished.Forms[category] = parts.unfinished()
			}
			unfinished.Selector = written.selector
		}
	}
	encoded, _ := json.Marshal(unfinished)
	return string(encoded)
}

// String writes the template in its catalog's source language.
func (template Template) String() string {
	if template.catalog == nil {
		return template.In("")
	}
	return template.In(template.catalog.source)
}

// Encode writes the template as text that DecodeTemplate reads back, so it
// can wait inside a page that does not know its language yet.
func (template Template) Encode() string {
	return Phrase{catalog: template.catalog, key: template.key}.Encode()
}

// DecodeTemplate reads a template that Encode wrote, from a catalog loaded
// in this program.
func DecodeTemplate(text string) (Template, bool) {
	phrase, ok := Decode(text)
	if !ok || len(phrase.arguments) > 0 {
		return Template{}, false
	}
	return Template{catalog: phrase.catalog, key: phrase.key}, true
}
