package design

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"

	"github.com/raitucarp/gomix/theme"
)

// Tokens adds what a design-token file sets to a design system: a file in
// the W3C Design Tokens format (2025.10), as Penpot, Tokens Studio for
// Figma or Tokens itself writes it, or a resolver document with its sets
// and modifiers written inline, as Resolver writes it. Tokens in gomix's
// groups (color, font, text, radius, role ...) go where those groups
// say; others go by type, named after their whole path, so a colour at
// brand.primary is the colour brand-primary. Params after Tokens can
// change what it set. Tokens panics if data cannot be read; ReadTokens
// returns the error instead.
func Tokens(data []byte) Param {
	param, err := ReadTokens(data)
	if err != nil {
		panic(err)
	}
	return param
}

// ReadTokens reads a design-token file or resolver document like Tokens,
// and returns an error for one it cannot read.
func ReadTokens(data []byte) (Param, error) {
	return readTokens(data, nil, "")
}

// TokensFile reads a design-token file or resolver document from fsys,
// such as an embed.FS, like Tokens; a resolver document's sources may be
// files beside it. It panics if the file cannot be read; ReadTokensFile
// returns the error instead.
func TokensFile(fsys fs.FS, name string) Param {
	param, err := ReadTokensFile(fsys, name)
	if err != nil {
		panic(err)
	}
	return param
}

// ReadTokensFile reads a design-token file or resolver document from fsys
// like TokensFile, and returns an error for one it cannot read.
func ReadTokensFile(fsys fs.FS, name string) (Param, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("design: %w", err)
	}
	return readTokens(data, fsys, path.Dir(name))
}

// readTokens reads data as a resolver document or a token file; fsys and
// directory find the files a resolver document refers to.
func readTokens(data []byte, fsys fs.FS, directory string) (Param, error) {
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("design: the tokens are not JSON: %w", err)
	}
	if _, isResolver := document["resolutionOrder"]; isResolver {
		resolved, err := resolve(document, fsys, directory)
		if err != nil {
			return nil, err
		}
		return resolved.param()
	}
	tokens, err := flatten(document)
	if err != nil {
		return nil, err
	}
	extension, _ := document["$extensions"].(map[string]any)
	return resolution{base: tokens, extension: extension}.param()
}

// param turns resolved tokens into params: the base tokens' variables,
// text styles, roles and default palette, dark mode's variables and roles,
// and a mode for each mode context.
func (resolved resolution) param() (Param, error) {
	base, err := tokenReader{resolved.base}.read(resolved.base, resolved.extension)
	if err != nil {
		return nil, err
	}
	var dark imported
	if resolved.dark != nil {
		if dark, err = (tokenReader{resolved.base.over(*resolved.dark)}).read(*resolved.dark, nil); err != nil {
			return nil, err
		}
	}
	params := base.params(dark)
	for _, mode := range resolved.modes {
		read, err := tokenReader{resolved.base.over(mode.tokens)}.read(mode.tokens, mode.extension)
		if err != nil {
			return nil, err
		}
		params = append(params, Mode(mode.name, read.params(imported{})...))
	}
	return Params(params...), nil
}

// params turns what tokens set into params, with dark mode's roles and
// variables over the light ones.
func (light imported) params(dark imported) []Param {
	var themeParams []theme.ThemeParam
	for _, variable := range light.variables {
		themeParams = append(themeParams, theme.Variable(variable.namespace, variable.class, variable.css))
	}
	for _, variable := range dark.variables {
		themeParams = append(themeParams, theme.DarkVariable(variable.namespace, variable.class, variable.css))
	}
	params := []Param{Settings(themeParams...)}
	roles := slices.Clone(light.roles)
	for _, darkRole := range dark.roles {
		index := slices.IndexFunc(roles, func(role importedRole) bool { return role.token == darkRole.token })
		if index < 0 {
			roles = append(roles, importedRole{token: darkRole.token, light: darkRole.light, dark: darkRole.light})
			continue
		}
		roles[index].dark = darkRole.light
	}
	for _, role := range roles {
		params = append(params, Role(role.token, LightDark(role.light, role.dark)))
	}
	if light.defaultPalette != "" {
		params = append(params, DefaultPalette(light.defaultPalette))
	}
	return params
}
