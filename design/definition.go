package design

import (
	"strings"
	"sync"
	"unicode"

	"github.com/raitucarp/gomix/theme"
)

// Definition is a design system as System describes it.
type Definition struct {
	name   string
	params []Param

	built    sync.Once
	extended sync.Once
	parts    parts
	theme    *theme.Theme
}

// System describes a design system by name. Its params add to it in
// order, on top of gomix's default theme unless Base gives another.
func System(name string, params ...Param) *Definition {
	return &Definition{name: name, params: params}
}

// Name returns the design system's name.
func (definition *Definition) Name() string { return definition.name }

// Slug returns the design system's name as it appears in markup and CSS:
// lower case, with a hyphen for each run of other characters.
func (definition *Definition) Slug() string {
	var slug strings.Builder
	hyphen := false
	for _, letter := range strings.ToLower(definition.name) {
		if unicode.IsLetter(letter) || unicode.IsDigit(letter) {
			if hyphen && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			slug.WriteRune(letter)
			hyphen = false
			continue
		}
		hyphen = true
	}
	return slug.String()
}

// Theme returns the theme the design system makes: the base theme with
// the design system's colour scales, text styles and settings.
func (definition *Definition) Theme() *theme.Theme {
	definition.build()
	return definition.theme
}

// build sorts the params and makes the theme, once, and registers the
// design system so pages that use it get its stylesheet.
func (definition *Definition) build() {
	definition.built.Do(func() {
		definition.parts = collect(definition.params)
		base := definition.parts.base
		if base == nil {
			base = theme.Default
		}
		params := append(append([]theme.ThemeParam{}, definition.parts.themeParams...), theme.Rename(definition.Slug()))
		definition.theme = theme.Extend(base, params...)
		register(definition)
	})
}
