package element

import (
	"strconv"
	"strings"
)

// ElementIdentifier is an element's id: what labels, forms, lists,
// popovers and commands name to point at it. Declare it once as a
// constant and use it in both places, so the two cannot drift apart:
//
//	const EmailField ElementIdentifier = "email"
//
//	Label(Text("Email")).For(EmailField)
//	Input().Element().Id(EmailField)
type ElementIdentifier string

// Part is the identifier of a part of the element this one names, such
// as "menu-trigger" for the trigger of "menu".
func (identifier ElementIdentifier) Part(name string) ElementIdentifier {
	return identifier + "-" + ElementIdentifier(name)
}

// Numbered is the identifier of one of the parts of the element this one
// names, by number, such as "menu-option-3".
func (identifier ElementIdentifier) Numbered(name string, number int) ElementIdentifier {
	return identifier.Part(name + "-" + strconv.Itoa(number))
}

// joinIdentifiers is identifiers as an attribute that lists them,
// separated by spaces.
func joinIdentifiers(identifiers []ElementIdentifier) string {
	words := make([]string, len(identifiers))
	for index, identifier := range identifiers {
		words[index] = string(identifier)
	}
	return strings.Join(words, " ")
}
