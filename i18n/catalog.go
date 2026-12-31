package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"
)

// Catalog holds a package's messages in every language it has, read from
// one JSON file per language, named by its tag: en.json, id.json,
// pt-BR.json. The source language's file has every message; the others
// may leave some out, which then fall back.
type Catalog struct {
	name     string
	source   Language
	messages map[Language]map[string]message
	keys     []string
}

// catalogs are the loaded catalogs by name, so a phrase written into a
// page can find its catalog again.
var catalogs = struct {
	sync.RWMutex
	byName map[string]*Catalog
}{byName: map[string]*Catalog{}}

// fileExtension ends the name of every catalog file.
const fileExtension = ".json"

// Load reads the catalog in folder of files, whose source language is
// source, and names it, usually by its package's import path. It checks
// every file: each message parses, the source language has all of them,
// and every translation has the source's placeholders.
func Load(name string, files fs.FS, folder string, source Language) (*Catalog, error) {
	entries, err := fs.ReadDir(files, folder)
	if err != nil {
		return nil, err
	}
	source, err = Parse(string(source))
	if err != nil {
		return nil, fmt.Errorf("the source language: %w", err)
	}
	catalog := &Catalog{name: name, source: source, messages: map[Language]map[string]message{}}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), fileExtension) {
			continue
		}
		language, err := Parse(strings.TrimSuffix(entry.Name(), fileExtension))
		if err != nil {
			return nil, fmt.Errorf("%s is not named by a language tag: %w", entry.Name(), err)
		}
		contents, err := fs.ReadFile(files, path.Join(folder, entry.Name()))
		if err != nil {
			return nil, err
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(contents, &raw); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		parsed := map[string]message{}
		for key, value := range raw {
			written, err := parseMessage(value)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", entry.Name(), key, err)
			}
			parsed[key] = written
		}
		catalog.messages[language] = parsed
	}
	sourceMessages, found := catalog.messages[source]
	if !found {
		return nil, fmt.Errorf("%s has no %s%s for its source language", folder, source, fileExtension)
	}
	for key := range sourceMessages {
		catalog.keys = append(catalog.keys, key)
	}
	sort.Strings(catalog.keys)
	for language, translated := range catalog.messages {
		for key, written := range translated {
			original, known := sourceMessages[key]
			if !known {
				return nil, fmt.Errorf("%s%s: %s is not in %s%s", language, fileExtension, key, source, fileExtension)
			}
			if !samePlaceholders(original.placeholders, written.placeholders) {
				return nil, fmt.Errorf("%s%s: %s has other placeholders than %s%s", language, fileExtension, key, source, fileExtension)
			}
		}
	}
	catalogs.Lock()
	catalogs.byName[name] = catalog
	catalogs.Unlock()
	return catalog, nil
}

// MustLoad is Load for a catalog embedded in the program, which panics on
// an error, as the code the gomix messages command writes does.
func MustLoad(name string, files fs.FS, folder string, source Language) *Catalog {
	catalog, err := Load(name, files, folder, source)
	if err != nil {
		panic("i18n: " + name + ": " + err.Error())
	}
	return catalog
}

// Source is the language the catalog is written in, which every message
// falls back to.
func (catalog *Catalog) Source() Language { return catalog.source }

// Languages are the languages the catalog has a file for, the source
// first and the rest by tag.
func (catalog *Catalog) Languages() []Language {
	languages := []Language{catalog.source}
	for language := range catalog.messages {
		if language != catalog.source {
			languages = append(languages, language)
		}
	}
	slices.Sort(languages[1:])
	return languages
}

// Keys are the catalog's messages, by key.
func (catalog *Catalog) Keys() []string { return catalog.keys }

// Placeholders are the placeholders of a message in the source language,
// in the order they first appear.
func (catalog *Catalog) Placeholders(key string) []Placeholder {
	return catalog.messages[catalog.source][key].placeholders
}

// Missing lists the messages a language's file leaves out, which a test
// can require to be none.
func (catalog *Catalog) Missing(language Language) []string {
	var missing []string
	for _, key := range catalog.keys {
		if _, found := catalog.messages[language][key]; !found {
			missing = append(missing, key)
		}
	}
	return missing
}

// say writes a message in language with its arguments, or its key when
// the catalog has no such message.
func (catalog *Catalog) say(language Language, key string, arguments map[string]Argument) string {
	if written, found := catalog.find(language, key); found {
		return written.say(language, arguments)
	}
	return key
}

// find is a message as language has it, falling back to broader languages
// and then to the source language.
func (catalog *Catalog) find(language Language, key string) (message, bool) {
	for _, tried := range append(language.fallbacks(), catalog.source) {
		if written, found := catalog.messages[tried][key]; found {
			return written, true
		}
	}
	return message{}, false
}
