package selectbox

import (
	"strings"

	"github.com/raitucarp/gomix/element"
)

// identifier derives the select's id from its field name, keeping the
// letters, digits, dashes and underscores, so that ids and anchor names
// stay valid and stable across renders.
func identifier(name string) element.ElementIdentifier {
	var id strings.Builder
	id.WriteString("gomix-select-")
	for _, letter := range name {
		switch {
		case letter >= 'a' && letter <= 'z', letter >= 'A' && letter <= 'Z', letter >= '0' && letter <= '9', letter == '-', letter == '_':
			id.WriteRune(letter)
		default:
			id.WriteByte('-')
		}
	}
	return element.ElementIdentifier(id.String())
}
