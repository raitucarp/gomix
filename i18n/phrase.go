package i18n

import (
	"encoding/json"
	"strings"
)

// Phrase is a message with its arguments, not yet in any language: a page
// says it in its own. The methods the gomix messages command writes
// return them.
type Phrase struct {
	catalog   *Catalog
	key       string
	arguments []Argument
}

// Phrase makes the phrase for a message of the catalog, as the methods
// the gomix messages command writes do.
func (catalog *Catalog) Phrase(key string, arguments ...Argument) Phrase {
	return Phrase{catalog: catalog, key: key, arguments: arguments}
}

// In says the phrase in a language.
func (phrase Phrase) In(language Language) string {
	if phrase.catalog == nil {
		return ""
	}
	arguments := make(map[string]Argument, len(phrase.arguments))
	for _, argument := range phrase.arguments {
		arguments[argument.name] = argument
	}
	return phrase.catalog.say(language, phrase.key, arguments)
}

// String says the phrase in its catalog's source language.
func (phrase Phrase) String() string {
	if phrase.catalog == nil {
		return ""
	}
	return phrase.In(phrase.catalog.source)
}

// encodedPhrase is a phrase as it travels inside a page until the page
// says it.
type encodedPhrase struct {
	Catalog   string            `json:"c"`
	Key       string            `json:"k"`
	Arguments []encodedArgument `json:"a,omitempty"`
}

type encodedArgument struct {
	Name   string `json:"n"`
	Text   string `json:"t,omitempty"`
	Number int    `json:"v,omitempty"`
	Whole  bool   `json:"w,omitempty"`
}

// Encode writes the phrase as text that Decode reads back, so it can wait
// inside a page that does not know its language yet.
func (phrase Phrase) Encode() string {
	encoded := encodedPhrase{Key: phrase.key}
	if phrase.catalog != nil {
		encoded.Catalog = phrase.catalog.name
	}
	for _, argument := range phrase.arguments {
		encoded.Arguments = append(encoded.Arguments, encodedArgument{
			Name: argument.name, Text: argument.text, Number: argument.number, Whole: argument.isWhole,
		})
	}
	written, _ := json.Marshal(encoded)
	return string(written)
}

// Decode reads a phrase that Encode wrote, from a catalog loaded in this
// program.
func Decode(text string) (Phrase, bool) {
	var encoded encodedPhrase
	if err := json.NewDecoder(strings.NewReader(text)).Decode(&encoded); err != nil {
		return Phrase{}, false
	}
	catalogs.RLock()
	catalog, found := catalogs.byName[encoded.Catalog]
	catalogs.RUnlock()
	if !found {
		return Phrase{}, false
	}
	phrase := Phrase{catalog: catalog, key: encoded.Key}
	for _, argument := range encoded.Arguments {
		phrase.arguments = append(phrase.arguments, Argument{
			name: argument.Name, text: argument.Text, number: argument.Number, isWhole: argument.Whole,
		})
	}
	return phrase, true
}
