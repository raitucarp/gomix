package design

import (
	"encoding/json"

	"github.com/raitucarp/gomix/theme"
)

// resolverVersion is the version of the resolver format Resolver writes.
const resolverVersion = "2025.10"

// colorSchemeModifier names the modifier that picks light or dark mode.
const colorSchemeModifier = "colorScheme"

// Resolver writes the design system as a resolver document of the W3C
// Design Tokens format (2025.10), to save as name.resolver.json: the
// tokens Tokens writes as its one set, dark mode as the dark context of a
// colorScheme modifier, and each mode as a modifier of its own whose "on"
// context holds what the mode changes. Everything is written inline, so
// the one file is the whole design system.
func (definition *Definition) Resolver() ([]byte, error) {
	definition.build()
	dark := variableTokens(definition.theme.ConditionalVariables(theme.DarkMode))
	if roles := roleTokens(definition.parts.roles, true); len(roles) > 1 {
		dark[roleGroup] = roles
	}
	modifiers := tokenGroup{colorSchemeModifier: modifier("light", []any{}, "dark", contextSources(dark))}
	order := []any{tokenGroup{"$ref": "#/sets/tokens"}, tokenGroup{"$ref": "#/modifiers/" + colorSchemeModifier}}
	for _, mode := range definition.parts.modes {
		modifiers[mode.name] = modifier("off", []any{}, "on", contextSources(mode.tokens()))
		order = append(order, tokenGroup{"$ref": "#/modifiers/" + mode.name})
	}
	return json.MarshalIndent(tokenGroup{
		"version":         resolverVersion,
		"name":            definition.name,
		"description":     definition.name + ", a design system described with gomix.",
		"sets":            tokenGroup{"tokens": tokenGroup{"sources": []any{definition.tokenDocument()}}},
		"modifiers":       modifiers,
		"resolutionOrder": order,
	}, "", "  ")
}

// modifier writes a modifier with two contexts, the first its default.
func modifier(first string, firstSources []any, second string, secondSources []any) tokenGroup {
	return tokenGroup{
		"contexts": tokenGroup{first: firstSources, second: secondSources},
		"default":  first,
	}
}

// contextSources writes a context's one inline source, or none when it
// changes nothing.
func contextSources(tokens tokenGroup) []any {
	if len(tokens) == 0 {
		return []any{}
	}
	return []any{tokens}
}

// tokens writes what a mode changes: its variables and its roles, each
// role's dark colour in gomix's extension.
func (mode *modeRecord) tokens() tokenGroup {
	document := variableTokens(theme.CreateTheme(mode.name, mode.parts.themeParams...).Variables())
	roles := roleTokens(mode.parts.roles, false)
	for _, role := range mode.parts.roles {
		path, named := tokenPath(string(role.token))
		dark, readable := roleValueToken(role.value.in(true))
		if named && readable && roles.isPresent(path) {
			roles.at(path)["$extensions"] = tokenGroup{extensionKey: tokenGroup{"dark": dark}}
		}
	}
	if len(roles) > 1 {
		document[roleGroup] = roles
	}
	if mode.parts.defaultPalette != "" {
		extension, _ := document["$extensions"].(tokenGroup)
		if extension == nil {
			extension = tokenGroup{extensionKey: tokenGroup{}}
			document["$extensions"] = extension
		}
		extension[extensionKey].(tokenGroup)["defaultPalette"] = string(mode.parts.defaultPalette)
	}
	return document
}

// isPresent says whether a token or group is at path.
func (group tokenGroup) isPresent(path []string) bool {
	current := group
	for _, name := range path {
		next, isGroup := current[name].(tokenGroup)
		if !isGroup {
			return false
		}
		current = next
	}
	return true
}
