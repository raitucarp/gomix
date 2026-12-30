package design

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
)

// Param is a part of a design system: a colour scale, a text style, a
// role, a mode, a component's look or any theme setting.
type Param interface {
	apply(parts *parts)
}

// paramFunction is a Param made of a function.
type paramFunction func(parts *parts)

func (function paramFunction) apply(parts *parts) { function(parts) }

// parts are a design system's params, sorted by what they set.
type parts struct {
	base           *theme.Theme
	themeParams    []theme.ThemeParam
	scales         []*scaleRecord
	textStyles     []string
	roles          []roleSetting
	defaultPalette ui.Palette
	modes          []*modeRecord
	components     []componentStyle
}

// collect sorts params into parts, in order.
func collect(params []Param) parts {
	var collected parts
	for _, param := range params {
		param.apply(&collected)
	}
	return collected
}

// Params groups params into one, so a design system can be built from
// pieces: a shared colour set, a brand's type.
func Params(params ...Param) Param {
	return paramFunction(func(parts *parts) {
		for _, param := range params {
			param.apply(parts)
		}
	})
}
