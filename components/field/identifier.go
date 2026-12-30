package field

import (
	"hash/fnv"
	"strconv"
)

// defaultIdentifier is the control's own id or, when it has none, an id
// derived from the field's content, so it is stable across renders and
// differs between fields with different labels or control names.
func defaultIdentifier(field *RootComponent) string {
	if field.control != nil {
		if identifier := attribute(field.control.node, "id"); identifier != "" {
			return identifier
		}
	}
	hash := fnv.New32a()
	hash.Write([]byte(field.element.Render()))
	return "gomix-field-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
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
