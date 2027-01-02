package field

import (
	"hash/fnv"
	"strconv"

	"github.com/raitucarp/gomix/internal/generatedname"
)

// defaultIdentifier is the control's own id or, when it has none, an id
// derived from the field's content, so it is stable across renders and
// differs between fields with different labels or control names. The
// generated names in the content end the id, for the page to number.
func defaultIdentifier(field *RootComponent) string {
	if field.control != nil {
		if identifier := attribute(field.control.node, "id"); identifier != "" {
			return identifier
		}
	}
	hashed, names := generatedname.Hashable(field.element.Render())
	hash := fnv.New32a()
	hash.Write([]byte(hashed))
	return "gomix-field-" + strconv.FormatUint(uint64(hash.Sum32()), 36) + names
}

// partIdentifier is the id of the index-th part of a kind: the first is
// "<field>-<kind>", later ones are numbered from 2.
func partIdentifier(field string, kind string, index int) string {
	identifier := field + "-" + kind
	if index > 0 {
		identifier += "-" + strconv.Itoa(index+1)
	}
	return identifier
}
