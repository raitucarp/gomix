package design

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// flatToken is a token of a design-token file, with the path of names
// that leads to it and the type it has or inherits.
type flatToken struct {
	path       []string
	kind       string
	value      any
	extensions map[string]any
}

// flatTokens are a file's tokens by dotted path, with their paths in the
// order the file gives them.
type flatTokens struct {
	byPath map[string]*flatToken
	order  []string
}

// flatten collects every token of a design-token document.
func flatten(document map[string]any) (flatTokens, error) {
	tokens := flatTokens{byPath: map[string]*flatToken{}}
	err := tokens.walk(document, document, nil, "", 0)
	return tokens, err
}

// walk collects the tokens of group, at path, whose tokens inherit kind.
func (tokens *flatTokens) walk(document map[string]any, group map[string]any, path []string, kind string, depth int) error {
	if depth > 64 {
		return fmt.Errorf("design: tokens nest too deep at %s", strings.Join(path, "."))
	}
	if declared, has := group["$type"].(string); has {
		kind = declared
	}
	if extended, has := group["$extends"].(string); has {
		target, found := groupAt(document, referencePath(extended))
		if !found {
			return fmt.Errorf("design: %s extends %s, which is no group", strings.Join(path, "."), extended)
		}
		if err := tokens.walk(document, target, path, kind, depth+1); err != nil {
			return err
		}
	}
	if _, isToken := group["$value"]; isToken {
		tokens.add(path, kind, group)
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(group)) {
		child, isGroup := group[name].(map[string]any)
		if !isGroup || (strings.HasPrefix(name, "$") && name != rootToken) {
			continue
		}
		childPath := append(slices.Clone(path), name)
		if name == rootToken {
			childPath = slices.Clone(path)
		}
		if err := tokens.walk(document, child, childPath, kind, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// add keeps a token, replacing one at the same path.
func (tokens *flatTokens) add(path []string, kind string, token map[string]any) {
	key := strings.Join(path, ".")
	if _, seen := tokens.byPath[key]; !seen {
		tokens.order = append(tokens.order, key)
	}
	if declared, has := token["$type"].(string); has {
		kind = declared
	}
	extensions, _ := token["$extensions"].(map[string]any)
	tokens.byPath[key] = &flatToken{path: path, kind: kind, value: token["$value"], extensions: extensions}
}

// over returns these tokens with others laid over them.
func (tokens flatTokens) over(others flatTokens) flatTokens {
	merged := flatTokens{byPath: maps.Clone(tokens.byPath), order: slices.Clone(tokens.order)}
	for _, key := range others.order {
		if _, seen := merged.byPath[key]; !seen {
			merged.order = append(merged.order, key)
		}
		merged.byPath[key] = others.byPath[key]
	}
	return merged
}

// groupAt returns the group at path in document.
func groupAt(document map[string]any, path []string) (map[string]any, bool) {
	current := document
	for _, name := range path {
		next, isGroup := current[name].(map[string]any)
		if !isGroup {
			return nil, false
		}
		current = next
	}
	return current, true
}

// referencePath reads the path of a reference, {color.brand.700}.
func referencePath(written string) []string {
	return strings.Split(strings.TrimSuffix(strings.TrimPrefix(written, "{"), "}"), ".")
}

// isReference says whether a value refers to another token, in either
// form the format allows: {group.token}, or an object holding a $ref JSON
// pointer.
func isReference(value any) (string, bool) {
	switch written := value.(type) {
	case string:
		if strings.HasPrefix(written, "{") && strings.HasSuffix(written, "}") && !strings.Contains(written[1:len(written)-1], "{") {
			key := strings.Join(referencePath(written), ".")
			return strings.TrimSuffix(key, "."+rootToken), true
		}
	case map[string]any:
		pointer, has := written["$ref"].(string)
		if has && len(written) == 1 && strings.HasPrefix(pointer, "#/") {
			var names []string
			for _, name := range strings.Split(pointer[2:], "/") {
				name = strings.ReplaceAll(strings.ReplaceAll(name, "~1", "/"), "~0", "~")
				if name == "$value" {
					break
				}
				if name != rootToken {
					names = append(names, name)
				}
			}
			return strings.Join(names, "."), true
		}
	}
	return "", false
}
