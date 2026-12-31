package i18n

import (
	"encoding/json"
	"fmt"
	"sort"
)

// message is one message in one language: a single text, or a form per
// plural category chosen by the number named selector.
type message struct {
	text         template
	forms        map[PluralCategory]template
	selector     string
	placeholders []Placeholder
}

// parseMessage reads a message's JSON value: a string, or an object of
// plural forms that has at least other.
func parseMessage(raw json.RawMessage) (message, error) {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		parts, err := parseTemplate(text)
		if err != nil {
			return message{}, err
		}
		placeholders, err := placeholdersOf(parts)
		return message{text: parts, placeholders: placeholders}, err
	}
	var written map[PluralCategory]string
	if err := json.Unmarshal(raw, &written); err != nil {
		return message{}, fmt.Errorf("a message is a string or an object of plural forms: %w", err)
	}
	if _, found := written[PluralOther]; !found {
		return message{}, fmt.Errorf("plural forms need other")
	}
	parsed := message{forms: map[PluralCategory]template{}}
	categories := make([]string, 0, len(written))
	for category := range written {
		categories = append(categories, string(category))
	}
	sort.Strings(categories)
	var all []template
	for _, name := range categories {
		category := PluralCategory(name)
		if !pluralCategories[category] {
			return message{}, fmt.Errorf("%q is not a plural category", category)
		}
		parts, err := parseTemplate(written[category])
		if err != nil {
			return message{}, err
		}
		parsed.forms[category] = parts
		all = append(all, parts)
	}
	placeholders, err := placeholdersOf(all...)
	if err != nil {
		return message{}, err
	}
	parsed.placeholders = placeholders
	parsed.selector, err = selectorOf(placeholders)
	return parsed, err
}

// selectorOf picks the number that chooses a plural form: the one named
// count, or the only number.
func selectorOf(placeholders []Placeholder) (string, error) {
	var numbers []string
	for _, placeholder := range placeholders {
		if placeholder.Number {
			if placeholder.Name == "count" {
				return placeholder.Name, nil
			}
			numbers = append(numbers, placeholder.Name)
		}
	}
	if len(numbers) != 1 {
		return "", fmt.Errorf("plural forms need a {count:number}, or exactly one number")
	}
	return numbers[0], nil
}

// say writes the message in language with its arguments.
func (written message) say(language Language, arguments map[string]Argument) string {
	if written.forms == nil {
		return written.text.say(arguments)
	}
	form, found := written.forms[language.Plural(arguments[written.selector].number)]
	if !found {
		form = written.forms[PluralOther]
	}
	return form.say(arguments)
}
