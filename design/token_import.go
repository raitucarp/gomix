package design

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
)

// importedVariable is a theme variable a token sets.
type importedVariable struct {
	namespace theme.Namespace
	class     string
	css       string
}

// importedRole is a role a token sets, with the dark colour its
// extension gives, if any.
type importedRole struct {
	token       ui.Token
	light, dark string
}

// imported is what a set of tokens sets.
type imported struct {
	variables      []importedVariable
	roles          []importedRole
	defaultPalette ui.Palette
}

// placement is where a token goes: a theme variable, a text style or a
// role.
type placement struct {
	namespace theme.Namespace
	class     string
	text      bool
	role      bool
}

// placeToken finds where a token goes: by the group of gomix's it is in,
// or else by its type, under a name made of its whole path.
func placeToken(token *flatToken) placement {
	if len(token.path) > 1 {
		top, name := token.path[0], className(token.path[1:])
		switch {
		case top == roleGroup:
			return placement{class: name, role: true}
		case top == typographyGroup && token.kind == "typography":
			return placement{namespace: theme.Text, class: name, text: true}
		}
		for namespace, mapping := range namespaceTokens {
			if mapping.group == top && (token.kind == mapping.kind || token.kind == "") {
				return placement{namespace: namespace, class: name}
			}
		}
	}
	name := className(token.path)
	if token.kind == "typography" {
		return placement{namespace: theme.Text, class: name, text: true}
	}
	if namespace, known := kindNamespaces[token.kind]; known {
		return placement{namespace: namespace, class: name}
	}
	return placement{namespace: theme.Custom, class: name}
}

// variable is the CSS variable a placed token sets.
func (place placement) variable() string {
	if place.role {
		return ui.Token(place.class).Property()
	}
	return theme.Default.VarKey(place.namespace, place.class)
}

// className joins a token path into a CSS name: lower case, with a hyphen
// between names and for every character a CSS name cannot hold.
func className(path []string) string {
	var name strings.Builder
	for index, part := range path {
		if index > 0 {
			name.WriteByte('-')
		}
		for _, letter := range part {
			switch {
			case unicode.IsLetter(letter) || unicode.IsDigit(letter) || letter == '_':
				name.WriteRune(unicode.ToLower(letter))
			default:
				name.WriteByte('-')
			}
		}
	}
	return name.String()
}

// tokenReader reads tokens as CSS, looking up the tokens they refer to.
type tokenReader struct {
	lookup flatTokens
}

// read turns tokens into the variables, text styles and roles they set.
func (reader tokenReader) read(tokens flatTokens, extension map[string]any) (imported, error) {
	var result imported
	for _, key := range tokens.order {
		token := tokens.byPath[key]
		place := placeToken(token)
		switch {
		case place.text:
			settings, err := reader.typography(token, 0)
			if err != nil {
				return result, err
			}
			for _, setting := range textSettings {
				if css, set := settings[setting.field]; set {
					result.variables = append(result.variables, importedVariable{theme.Text, place.class + setting.suffix, css})
				}
			}
		case place.role:
			light, err := reader.css(token, token.value, 0)
			if err != nil {
				return result, err
			}
			dark := light
			if written, has := gomixExtension(token.extensions)["dark"]; has {
				if dark, err = reader.css(token, written, 0); err != nil {
					return result, err
				}
			}
			result.roles = append(result.roles, importedRole{ui.Token(place.class), light, dark})
		default:
			css, err := reader.css(token, token.value, 0)
			if err != nil {
				return result, err
			}
			result.variables = append(result.variables, importedVariable{place.namespace, place.class, css})
		}
	}
	own := gomixExtension(extension)
	if css, has := own["css"].(map[string]any); has {
		for _, property := range slices.Sorted(maps.Keys(css)) {
			if value, isText := css[property].(string); isText {
				namespace, class := variableFor(property)
				result.variables = append(result.variables, importedVariable{namespace, class, value})
			}
		}
	}
	if palette, has := own["defaultPalette"].(string); has {
		result.defaultPalette = ui.Palette(palette)
	}
	return result, nil
}

// css reads value, which token holds or refers to, as CSS: a reference to
// a variable for a reference, else the value as its type reads it.
func (reader tokenReader) css(token *flatToken, value any, depth int) (string, error) {
	if key, refers := isReference(value); refers {
		target, found := reader.lookup.byPath[key]
		if !found {
			return "", fmt.Errorf("design: %s refers to %s, which is no token", strings.Join(token.path, "."), key)
		}
		return "var(" + placeToken(target).variable() + ")", nil
	}
	read, known := kindReaders[token.kind]
	if !known {
		read = textCSS
	}
	css, readable := read(reader.substitute(value))
	if !readable {
		return "", fmt.Errorf("design: %s is not a %s token: %s", strings.Join(token.path, "."), token.kind, describe(value))
	}
	return css, nil
}

// typography reads a typography token's fields as CSS, following a
// reference to another typography token.
func (reader tokenReader) typography(token *flatToken, depth int) (map[string]string, error) {
	value := token.value
	if key, refers := isReference(value); refers {
		target, found := reader.lookup.byPath[key]
		if !found || depth > 16 {
			return nil, fmt.Errorf("design: %s refers to %s, which is no typography token", strings.Join(token.path, "."), key)
		}
		return reader.typography(target, depth+1)
	}
	fields, isObject := value.(map[string]any)
	if !isObject {
		return nil, fmt.Errorf("design: %s is not a typography token: %s", strings.Join(token.path, "."), describe(value))
	}
	settings := map[string]string{}
	for _, setting := range textSettings {
		field, set := fields[setting.field]
		if !set {
			continue
		}
		css, readable := setting.read(reader.substitute(field))
		if !readable {
			if fallback, isPixels := pixelCSS(field); isPixels && setting.field == "fontSize" {
				css, readable = fallback, true
			}
		}
		if !readable {
			return nil, fmt.Errorf("design: %s has a %s that cannot be read: %s", strings.Join(token.path, "."), setting.field, describe(field))
		}
		settings[setting.field] = css
	}
	return settings, nil
}

// substitute copies value with every reference inside it written as the
// variable of the token it refers to, so composite values can refer to
// other tokens.
func (reader tokenReader) substitute(value any) any {
	if key, refers := isReference(value); refers {
		if target, found := reader.lookup.byPath[key]; found {
			return "var(" + placeToken(target).variable() + ")"
		}
		return value
	}
	switch written := value.(type) {
	case map[string]any:
		copied := make(map[string]any, len(written))
		for name, field := range written {
			copied[name] = reader.substitute(field)
		}
		return copied
	case []any:
		copied := make([]any, len(written))
		for index, item := range written {
			copied[index] = reader.substitute(item)
		}
		return copied
	}
	return value
}

// gomixExtension returns gomix's part of an $extensions object.
func gomixExtension(extensions map[string]any) map[string]any {
	own, _ := extensions[extensionKey].(map[string]any)
	return own
}

// variableFor finds the namespace and class of a CSS variable gomix's
// extension keeps, such as --animate-pulse: the namespace with the
// longest name that starts it, or Custom.
func variableFor(property string) (theme.Namespace, string) {
	best, class := theme.Custom, strings.TrimPrefix(property, "--")
	for _, namespace := range namespaces {
		prefix := theme.Default.VarKey(namespace, "") + "-"
		if rest, found := strings.CutPrefix(property, prefix); found && len(prefix) > len(theme.Default.VarKey(best, "")) {
			best, class = namespace, rest
		}
	}
	if best == theme.Custom {
		return theme.Custom, strings.TrimPrefix(property, "--")
	}
	return best, class
}

// namespaces are the theme's namespaces besides Custom.
var namespaces = []theme.Namespace{
	theme.Color, theme.Font, theme.Text, theme.FontWeight, theme.Tracking,
	theme.Leading, theme.Breakpoint, theme.Container, theme.Spacing,
	theme.Radius, theme.Shadow, theme.InsetShadow, theme.DropShadow,
	theme.TextShadow, theme.Blur, theme.Perspective, theme.Aspect,
	theme.Ease, theme.Animate,
}
