package design

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/theme"
)

// Tokens writes the design system as a design-token file in the W3C
// Design Tokens format (2025.10), to save as name.tokens.json: its colour
// scales and other variables that differ from gomix's default theme, the
// scales its roles use, its text styles as typography tokens and its
// roles in light mode, referring to the scale steps they use. Values the
// format has no type for keep their CSS in gomix's extension, so Tokens
// reads them back. Resolver writes dark mode and the modes as well.
func (definition *Definition) Tokens() ([]byte, error) {
	return json.MarshalIndent(definition.tokenDocument(), "", "  ")
}

// tokenDocument builds the design system's token file.
func (definition *Definition) tokenDocument() tokenGroup {
	definition.build()
	variables := changed(definition.theme.Variables(), theme.Default.Variables())
	for _, role := range definition.parts.roles {
		addScale(variables, definition.theme.Variables(), role.value.scale)
	}
	document := variableTokens(variables)
	document["$description"] = definition.name + ", a design system described with gomix."
	if roles := roleTokens(definition.parts.roles, false); len(roles) > 1 {
		document[roleGroup] = roles
	}
	extension := tokenGroup{"name": definition.name}
	if definition.parts.defaultPalette != "" {
		extension["defaultPalette"] = string(definition.parts.defaultPalette)
	}
	if css, has := document["$extensions"].(tokenGroup); has {
		maps.Copy(extension, css[extensionKey].(tokenGroup))
	}
	document["$extensions"] = tokenGroup{extensionKey: extension}
	return document
}

// addScale copies every variable of scale, light, dark and translucent,
// from all into variables.
func addScale(variables theme.Variables, all theme.Variables, scale string) {
	if scale == "" {
		return
	}
	for class, value := range all[theme.Color] {
		if strings.HasPrefix(class, scale+"-") {
			if variables[theme.Color] == nil {
				variables[theme.Color] = theme.UtilityClass{}
			}
			variables[theme.Color][class] = value
		}
	}
}

// variableTokens writes variables as token groups, one per namespace,
// with text styles as typography tokens and what the format cannot hold
// in gomix's extension, as CSS custom properties.
func variableTokens(variables theme.Variables) tokenGroup {
	document := tokenGroup{}
	css := tokenGroup{}
	keep := func(namespace theme.Namespace, class string) {
		css[theme.Default.VarKey(namespace, class)] = variables[namespace][class]
	}
	for _, namespace := range slices.Sorted(maps.Keys(variables)) {
		if namespace == theme.Text {
			textTokens(document, variables[theme.Text], keep)
			continue
		}
		mapping, typed := namespaceTokens[namespace]
		for _, class := range slices.Sorted(maps.Keys(variables[namespace])) {
			path, named := tokenPath(class)
			written, readable := any(nil), false
			if typed && named {
				written, readable = mapping.write(variables[namespace][class])
			}
			if !readable {
				keep(namespace, class)
				continue
			}
			group, has := document[mapping.group].(tokenGroup)
			if !has {
				group = tokenGroup{"$type": mapping.kind}
				document[mapping.group] = group
			}
			group.put(path, tokenGroup{"$value": written})
		}
	}
	if len(css) > 0 {
		document["$extensions"] = tokenGroup{extensionKey: tokenGroup{"css": css}}
	}
	return document
}

// textTokens writes each text style as a typography token, keeping
// settings the format cannot hold as CSS.
func textTokens(document tokenGroup, text theme.UtilityClass, keep func(theme.Namespace, string)) {
	group := tokenGroup{"$type": "typography"}
	for _, name := range slices.Sorted(maps.Keys(text)) {
		if strings.Contains(name, "--") {
			if _, hasSize := text[strings.Split(name, "--")[0]]; !hasSize {
				keep(theme.Text, name)
			}
			continue
		}
		path, named := tokenPath(name)
		if !named {
			for _, setting := range textSettings {
				if _, set := text[name+setting.suffix]; set {
					keep(theme.Text, name+setting.suffix)
				}
			}
			continue
		}
		fields := tokenGroup{}
		for _, setting := range textSettings {
			css, set := text[name+setting.suffix]
			if !set {
				continue
			}
			if written, readable := setting.write(css); readable {
				fields[setting.field] = written
			} else {
				keep(theme.Text, name+setting.suffix)
			}
		}
		if len(fields) > 0 {
			group.put(path, tokenGroup{"$value": fields})
		}
	}
	if len(group) > 1 {
		document[typographyGroup] = group
	}
}

// roleTokens writes roles as colour tokens for light or dark mode: a
// reference to the scale step a role uses, or its colour.
func roleTokens(roles []roleSetting, dark bool) tokenGroup {
	group := tokenGroup{"$type": "color"}
	for _, role := range roles {
		written, readable := roleValueToken(role.value.in(dark))
		if !readable {
			continue
		}
		path, named := tokenPath(string(role.token))
		if named {
			group.put(path, tokenGroup{"$value": written})
		}
	}
	return group
}

// roleValueToken writes a role's CSS: a reference for a colour variable,
// or a colour.
func roleValueToken(css string) (any, bool) {
	inside, isVariable := strings.CutPrefix(css, "var(--color-")
	if isVariable && strings.HasSuffix(inside, ")") {
		if path, named := tokenPath(strings.TrimSuffix(inside, ")")); named {
			return reference(namespaceTokens[theme.Color].group, path), true
		}
	}
	return colorToken(css)
}
