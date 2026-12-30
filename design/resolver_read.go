package design

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
)

// resolution is a resolver document worked out: the tokens every context
// shares, the tokens of dark mode, and the tokens of each mode.
type resolution struct {
	base      flatTokens
	extension map[string]any
	dark      *flatTokens
	modes     []resolvedMode
}

// resolvedMode is a mode a modifier context makes.
type resolvedMode struct {
	name      string
	tokens    flatTokens
	extension map[string]any
}

// resolverDocument reads sources for a resolver document.
type resolverDocument struct {
	document  map[string]any
	fsys      fs.FS
	directory string
}

// resolve works a resolver document out: sets and the default context of
// each modifier, in resolution order, make the base tokens; a modifier
// whose contexts are light and dark, or that is named colorScheme, gives
// dark mode; every other context besides a modifier's default becomes a
// mode, named after the modifier for an "on" context and after the
// context otherwise.
func resolve(document map[string]any, fsys fs.FS, directory string) (resolution, error) {
	reader := resolverDocument{document, fsys, directory}
	if version, _ := document["version"].(string); version == "" {
		return resolution{}, fmt.Errorf("design: the resolver document has no version")
	}
	order, isList := document["resolutionOrder"].([]any)
	if !isList {
		return resolution{}, fmt.Errorf("design: the resolver document's resolutionOrder is not a list")
	}
	var resolved resolution
	base := map[string]any{}
	for _, item := range order {
		kind, name, entry, err := reader.orderEntry(item)
		if err != nil {
			return resolution{}, err
		}
		if kind == "set" {
			if err := reader.mergeSources(base, entry["sources"]); err != nil {
				return resolution{}, err
			}
			continue
		}
		if err := reader.modifier(&resolved, base, name, entry); err != nil {
			return resolution{}, err
		}
	}
	tokens, err := flatten(base)
	if err != nil {
		return resolution{}, err
	}
	resolved.base = tokens
	resolved.extension, _ = base["$extensions"].(map[string]any)
	return resolved, nil
}

// orderEntry reads an item of the resolution order: a reference to a set
// or modifier, or one written inline.
func (reader resolverDocument) orderEntry(item any) (kind string, name string, entry map[string]any, err error) {
	fields, isObject := item.(map[string]any)
	if !isObject {
		return "", "", nil, fmt.Errorf("design: a resolutionOrder item is not an object")
	}
	if pointer, refers := fields["$ref"].(string); refers {
		names := strings.Split(strings.TrimPrefix(pointer, "#/"), "/")
		if len(names) != 2 || (names[0] != "sets" && names[0] != "modifiers") {
			return "", "", nil, fmt.Errorf("design: resolutionOrder refers to %s, which is no set or modifier", pointer)
		}
		group, _ := reader.document[names[0]].(map[string]any)
		entry, found := group[names[1]].(map[string]any)
		if !found {
			return "", "", nil, fmt.Errorf("design: resolutionOrder refers to %s, which is missing", pointer)
		}
		return strings.TrimSuffix(names[0], "s"), names[1], entry, nil
	}
	kind, _ = fields["type"].(string)
	name, _ = fields["name"].(string)
	if kind != "set" && kind != "modifier" {
		return "", "", nil, fmt.Errorf("design: an inline resolutionOrder item has type %q", kind)
	}
	return kind, name, fields, nil
}

// modifier applies a modifier: its default context joins the base
// tokens, and its other contexts become dark mode or modes.
func (reader resolverDocument) modifier(resolved *resolution, base map[string]any, name string, entry map[string]any) error {
	contexts, isObject := entry["contexts"].(map[string]any)
	if !isObject || len(contexts) == 0 {
		return fmt.Errorf("design: modifier %s has no contexts", name)
	}
	names := slices.Sorted(maps.Keys(contexts))
	chosen, _ := entry["default"].(string)
	if chosen == "" {
		chosen = names[0]
	}
	if _, found := contexts[chosen]; !found {
		return fmt.Errorf("design: modifier %s has no %s context", name, chosen)
	}
	if err := reader.mergeSources(base, contexts[chosen]); err != nil {
		return err
	}
	colorScheme := name == colorSchemeModifier || (len(contexts) == 2 && contexts["light"] != nil && contexts["dark"] != nil)
	for _, context := range names {
		if context == chosen {
			continue
		}
		document := map[string]any{}
		if err := reader.mergeSources(document, contexts[context]); err != nil {
			return err
		}
		tokens, err := flatten(document)
		if err != nil {
			return err
		}
		if colorScheme && context == "dark" {
			resolved.dark = &tokens
			continue
		}
		mode := context
		if context == "on" {
			mode = name
		}
		extension, _ := document["$extensions"].(map[string]any)
		resolved.modes = append(resolved.modes, resolvedMode{name: mode, tokens: tokens, extension: extension})
	}
	return nil
}

// mergeSources merges each source into document in order: an inline token
// document, a reference to a set, or a reference to a file beside the
// resolver document.
func (reader resolverDocument) mergeSources(document map[string]any, sources any) error {
	list, isList := sources.([]any)
	if !isList {
		return fmt.Errorf("design: sources are not a list")
	}
	for _, source := range list {
		fields, isObject := source.(map[string]any)
		if !isObject {
			return fmt.Errorf("design: a source is not an object")
		}
		pointer, refers := fields["$ref"].(string)
		if !refers {
			deepMerge(document, fields)
			continue
		}
		loaded, err := reader.load(pointer)
		if err != nil {
			return err
		}
		if err := reader.mergeSources(document, loaded); err != nil {
			return err
		}
	}
	return nil
}

// load reads what a source refers to, as a list of sources.
func (reader resolverDocument) load(pointer string) (any, error) {
	if set, isSet := strings.CutPrefix(pointer, "#/sets/"); isSet {
		sets, _ := reader.document["sets"].(map[string]any)
		entry, found := sets[set].(map[string]any)
		if !found {
			return nil, fmt.Errorf("design: a source refers to set %s, which is missing", set)
		}
		return entry["sources"], nil
	}
	if reader.fsys == nil {
		return nil, fmt.Errorf("design: a source refers to the file %s; read the resolver document with TokensFile", pointer)
	}
	data, err := fs.ReadFile(reader.fsys, path.Join(reader.directory, pointer))
	if err != nil {
		return nil, fmt.Errorf("design: %w", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("design: %s is not JSON: %w", pointer, err)
	}
	return []any{document}, nil
}

// deepMerge lays source over target: groups merge, and anything else,
// tokens included, replaces what was there.
func deepMerge(target map[string]any, source map[string]any) {
	for name, value := range source {
		sourceGroup, isGroup := value.(map[string]any)
		targetGroup, hasGroup := target[name].(map[string]any)
		_, sourceIsToken := sourceGroup["$value"]
		if isGroup && hasGroup && !sourceIsToken {
			deepMerge(targetGroup, sourceGroup)
			continue
		}
		if isGroup {
			copied := map[string]any{}
			deepMerge(copied, sourceGroup)
			target[name] = copied
			continue
		}
		target[name] = value
	}
}
