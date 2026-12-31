package design

import (
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// TextSetting is one setting of a text style besides its size.
type TextSetting struct {
	suffix string
	value  string
}

// LineHeight sets a text style's line height as a multiple of its size.
func LineHeight(multiple float64) TextSetting {
	return TextSetting{"line-height", strconv.FormatFloat(multiple, 'f', -1, 64)}
}

// Weight sets a text style's font weight, from 1 to 1000.
func Weight(weight int) TextSetting {
	return TextSetting{"font-weight", strconv.Itoa(weight)}
}

// LetterSpacing sets a text style's letter spacing.
func LetterSpacing(spacing value.Value) TextSetting {
	return TextSetting{"letter-spacing", spacing.Value()}
}

// FontFamily sets a text style's fonts, in order of preference.
func FontFamily(fonts ...string) TextSetting {
	quoted := make([]string, len(fonts))
	for index, font := range fonts {
		quoted[index] = font
		if strings.ContainsRune(font, ' ') {
			quoted[index] = strconv.Quote(font)
		}
	}
	return TextSetting{"font-family", strings.Join(quoted, ", ")}
}

// TextStyle adds a named text style, such as "heading" or "caption": a
// size and, optionally, line height, weight, letter spacing and fonts.
// Typography applies it to an element.
func TextStyle(name string, size value.Value, settings ...TextSetting) Param {
	return paramFunction(func(parts *parts) {
		parts.textStyles = append(parts.textStyles, name)
		parts.themeParams = append(parts.themeParams, theme.Variable(theme.Text, name, size.Value()))
		for _, setting := range settings {
			parts.themeParams = append(parts.themeParams, theme.Variable(theme.Text, name+"--"+setting.suffix, setting.value))
		}
	})
}

// Typography styles an element with a text style of the design system in
// effect: its size, and its line height, weight, letter spacing and fonts
// where the style sets them.
func Typography(name string) styles.ApplyProp {
	return func(style *styles.Style) styles.StyleProp {
		properties := styles.Properties{"font-size": theme.Default.UseVarKey(theme.Text, name)}
		for _, suffix := range []string{"line-height", "font-weight", "letter-spacing", "font-family"} {
			properties[suffix] = theme.Default.UseVarKey(theme.Text, name+"--"+suffix)
		}
		return &properties
	}
}
