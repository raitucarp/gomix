//gomix:alias OpenProps

// Package openprops is the Open Props design-token system as a gomix theme
// preset.
//
// Use the whole preset as the app theme:
//
//	gomix.Theme(openprops.Theme())
//
// or layer its tokens onto another theme:
//
//	gomix.Theme(theme.Extend(theme.Default, openprops.Params()...))
//
// Every Open Props variable is available as a typed Token constant
// (openprops.Gray5, openprops.Size3, openprops.Ease3, openprops.Shadow2, …).
// A Token is a value.Value that renders var(--name), so it can be passed to
// any style that accepts a value:
//
//	styles.WBy(openprops.SizeContent2)
//
// The variables keep their upstream names (--gray-5, --size-3, …), so the
// Open Props documentation applies unchanged.
package openprops

//go:generate go run ./internal/gen -out .

import (
	"github.com/raitucarp/gomix/theme"
)

// Token is an Open Props custom property. It renders as var(--name).
type Token string

// Value implements value.Value.
func (t Token) Value() string { return "var(" + string(t) + ")" }

// Name returns the custom property name, including the leading dashes.
func (t Token) Name() string { return string(t) }

// Media is a media query condition from Open Props' custom media, such as
// "(prefers-color-scheme: dark)". Browsers don't support custom media, so
// the preset provides the expanded query.
type Media string

// Query returns the condition, ready to follow @media.
func (m Media) Query() string { return string(m) }

type variable struct{ name, value string }

type keyframe struct{ name, body string }

// conditional holds tokens that apply only inside an at-rule condition,
// such as dark mode or a @supports check.
type conditional struct {
	condition string
	variables []variable
	keyframes []keyframe
}

// Theme returns a new theme containing every Open Props token, its
// keyframes, its conditional overrides (dark mode, @supports) and the
// Aliases that map gomix's own variables onto Open Props.
func Theme() *theme.Theme {
	return theme.CreateTheme("openprops", append(Params(), Aliases()...)...)
}

// Params returns the Open Props tokens as theme params, for layering them
// onto another theme with theme.Extend or theme.CreateTheme. Add Aliases()
// as well to make that theme's utilities use Open Props values.
func Params() []theme.ThemeParam {
	params := make([]theme.ThemeParam, 0, len(variables)+len(keyframes))

	for _, v := range variables {
		params = append(params, theme.Variable(theme.Custom, v.name, v.value))
	}
	for _, k := range keyframes {
		params = append(params, theme.KeyframeVar(k.name, k.body))
	}
	for _, c := range conditionals {
		for _, v := range c.variables {
			params = append(params, theme.ConditionalVariable(c.condition, theme.Custom, v.name, v.value))
		}
		for _, k := range c.keyframes {
			params = append(params, theme.ConditionalKeyframe(c.condition, k.name, k.body))
		}
	}
	return params
}
