package design

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// extensionKey names gomix's own data in a design-token file, as the
// format asks: a reversed domain.
const extensionKey = "name.raitucarp.gomix"

// rootToken is the name of a group's own token, for a name that is both a
// token and a group, such as white beside white-alpha-50.
const rootToken = "$root"

// tokenGroup is a group of a design-token file, or a token when it has a
// $value. It writes its keys in a natural order: the format's own keys
// first, then numbers by value, then names.
type tokenGroup map[string]any

// MarshalJSON writes the group with its keys in natural order.
func (group tokenGroup) MarshalJSON() ([]byte, error) {
	var written bytes.Buffer
	written.WriteByte('{')
	for index, key := range slices.SortedFunc(maps.Keys(group), naturalOrder) {
		if index > 0 {
			written.WriteByte(',')
		}
		name, _ := json.Marshal(key)
		value, err := json.Marshal(group[key])
		if err != nil {
			return nil, err
		}
		written.Write(name)
		written.WriteByte(':')
		written.Write(value)
	}
	written.WriteByte('}')
	return written.Bytes(), nil
}

// formatKeys are the format's own keys, in the order they are written.
var formatKeys = []string{"$schema", "$type", "$value", "$description", "$deprecated", "$extends", "$extensions", rootToken}

// naturalOrder puts the format's keys first, then numbers by value, then
// names.
func naturalOrder(first string, second string) int {
	firstFormat, secondFormat := slices.Index(formatKeys, first), slices.Index(formatKeys, second)
	switch {
	case firstFormat >= 0 && secondFormat >= 0:
		return firstFormat - secondFormat
	case firstFormat >= 0:
		return -1
	case secondFormat >= 0:
		return 1
	}
	firstNumber, firstError := strconv.ParseFloat(first, 64)
	secondNumber, secondError := strconv.ParseFloat(second, 64)
	switch {
	case firstError == nil && secondError == nil:
		return compareNumbers(firstNumber, secondNumber)
	case firstError == nil:
		return -1
	case secondError == nil:
		return 1
	}
	return strings.Compare(first, second)
}

// compareNumbers orders two numbers.
func compareNumbers(first float64, second float64) int {
	switch {
	case first < second:
		return -1
	case first > second:
		return 1
	}
	return 0
}

// isToken says whether a group is a token.
func (group tokenGroup) isToken() bool {
	_, hasValue := group["$value"]
	return hasValue
}

// put places token at path below the group, making groups on the way. A
// name that is already a token becomes a group holding it as $root.
func (group tokenGroup) put(path []string, token tokenGroup) {
	current := group
	for _, name := range path {
		next, isGroup := current[name].(tokenGroup)
		switch {
		case !isGroup:
			next = tokenGroup{}
			current[name] = next
		case next.isToken():
			next = tokenGroup{rootToken: next}
			current[name] = next
		}
		current = next
	}
	if len(current) == 0 && len(path) > 0 {
		parent := group.at(path[:len(path)-1])
		parent[path[len(path)-1]] = token
		return
	}
	current[rootToken] = token
}

// at returns the group at path, which put has made.
func (group tokenGroup) at(path []string) tokenGroup {
	current := group
	for _, name := range path {
		current = current[name].(tokenGroup)
	}
	return current
}

// tokenPath splits a theme class into the names of a token path, as
// brand-dark-700 becomes brand, dark, 700. It refuses a class whose names
// the format does not allow.
func tokenPath(class string) ([]string, bool) {
	if class == "" {
		return nil, true
	}
	path := strings.Split(class, "-")
	for _, name := range path {
		if name == "" || strings.ContainsAny(name, ".{}") || strings.HasPrefix(name, "$") {
			return nil, false
		}
	}
	return path, true
}

// reference writes a reference to the token at path in group.
func reference(group string, path []string) string {
	return "{" + strings.Join(append([]string{group}, path...), ".") + "}"
}
