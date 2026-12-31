package i18n

import (
	"fmt"
	"slices"
)

// Placeholder is a value a message takes: its name and whether it is a
// whole number. The gomix messages command makes each one a parameter.
type Placeholder struct {
	Name   string
	Number bool
}

// placeholdersOf lists a message's placeholders in the order they first
// appear, checking that each keeps one kind.
func placeholdersOf(templates ...template) ([]Placeholder, error) {
	var found []Placeholder
	for _, parts := range templates {
		for _, part := range parts {
			if part.name == "" {
				continue
			}
			index := slices.IndexFunc(found, func(placeholder Placeholder) bool { return placeholder.Name == part.name })
			if index < 0 {
				found = append(found, Placeholder{Name: part.name, Number: part.number})
				continue
			}
			if found[index].Number != part.number {
				return nil, fmt.Errorf("{%s} is a number in one place and text in another", part.name)
			}
		}
	}
	return found, nil
}

// samePlaceholders reports whether two lists hold the same placeholders,
// in any order.
func samePlaceholders(first, second []Placeholder) bool {
	if len(first) != len(second) {
		return false
	}
	for _, placeholder := range first {
		if !slices.Contains(second, placeholder) {
			return false
		}
	}
	return true
}
