package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

func BackdropFilterNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): "none",
		}
	}
}

func BackdropFilter(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): val.Value(),
		}
	}
}

func BackdropBlurXs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "xs")),
		}
	}
}
func BackdropBlurSm() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "sm")),
		}
	}
}
func BackdropBlurMd() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "md")),
		}
	}
}
func BackdropBlurLg() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "lg")),
		}
	}
}
func BackdropBlurXl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "xl")),
		}
	}
}
func BackdropBlur2xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "2xl")),
		}
	}
}
func BackdropBlur3xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "3xl")),
		}
	}
}

func BackdropBlurNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): "none",
		}
	}
}

func BackdropBlur(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): fmt.Sprintf("blur(%s)", val.Value()),
		}
	}
}

func BackdropBrightness(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("brightness(%v%%)", v)
		case value.Value:
			prop = fmt.Sprintf("brightness(%s)", v.Value())
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}

func BackdropContrast(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("contrast(%v%%)", v)
		case value.Value:
			prop = fmt.Sprintf("contrast(%s)", v.Value())
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}

func BackdropGrayscale(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string

		if len(val) <= 0 {
			prop = "100%"
		} else {
			switch v := val[0].(type) {
			case int, float32, float64:
				prop = fmt.Sprintf("grayscale(%v%%)", v)
			case value.Value:
				prop = fmt.Sprintf("grayscale(%s)", v.Value())
			}
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}

func BackdropHueRotate(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int:
			if v < 0 {
				prop = fmt.Sprintf("hue-rotate(calc(%ddeg * -1))", v)
			} else {
				prop = fmt.Sprintf("hue-rotate(%ddeg)", v)
			}
		case float32:
			if v < 0 {
				prop = fmt.Sprintf("hue-rotate(calc(%fdeg * -1))", v)
			} else {
				prop = fmt.Sprintf("hue-rotate(%fdeg)", v)
			}
		case float64:
			if v < 0 {
				prop = fmt.Sprintf("hue-rotate(calc(%fdeg * -1))", v)
			} else {
				prop = fmt.Sprintf("hue-rotate(%fdeg)", v)
			}
		case value.Value:
			prop = fmt.Sprintf("hue-rotate(%s)", v.Value())
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}

func BackdropInvert(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string

		if len(val) <= 0 {
			prop = "100%"
		} else {
			switch v := val[0].(type) {
			case int, float32, float64:
				prop = fmt.Sprintf("invert(%v%%)", v)
			case value.Value:
				prop = fmt.Sprintf("invert(%s)", v.Value())
			}
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}

func BackdropSaturate(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("saturate(%v%%)", v)
		case value.Value:
			prop = fmt.Sprintf("saturate(%s)", v.Value())
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}

func BackdropSepia(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string

		if len(val) <= 0 {
			prop = "100%"
		} else {
			switch v := val[0].(type) {
			case int, float32, float64:
				prop = fmt.Sprintf("sepia(%v%%)", v)
			case value.Value:
				prop = fmt.Sprintf("sepia(%s)", v.Value())
			}
		}

		return &Properties{
			string(backdropFilterProp): prop,
		}
	}
}
