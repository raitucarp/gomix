package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

func FilterNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): "none",
		}
	}
}

func Filter(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): val.Value(),
		}
	}
}

func BlurXs() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "xs")),
		}
	}
}
func BlurSm() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "sm")),
		}
	}
}
func BlurMd() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "md")),
		}
	}
}
func BlurLg() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "lg")),
		}
	}
}
func BlurXl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "xl")),
		}
	}
}
func Blur2xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "2xl")),
		}
	}
}
func Blur3xl() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, "3xl")),
		}
	}
}

func BlurNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): "none",
		}
	}
}

func Blur(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): fmt.Sprintf("blur(%s)", val.Value()),
		}
	}
}

func Brightness(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("brightness(%v%%)", v)
		case value.Value:
			prop = fmt.Sprintf("brightness(%s)", v.Value())
		}

		return &Properties{
			string(filterProp): prop,
		}
	}
}

func Contrast(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("contrast(%v%%)", v)
		case value.Value:
			prop = fmt.Sprintf("contrast(%s)", v.Value())
		}

		return &Properties{
			string(filterProp): prop,
		}
	}
}

func Grayscale(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string

		if len(val) <= 0 {
			prop = "grayscale(100%)"
		} else {
			switch v := val[0].(type) {
			case int, float32, float64:
				prop = fmt.Sprintf("grayscale(%v%%)", v)
			case value.Value:
				prop = fmt.Sprintf("grayscale(%s)", v.Value())
			}
		}

		return &Properties{
			string(filterProp): prop,
		}
	}
}

func HueRotate(val any) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): "hue-rotate(" + degreesOf(val) + ")",
		}
	}
}

func Invert(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string

		if len(val) <= 0 {
			prop = "invert(100%)"
		} else {
			switch v := val[0].(type) {
			case int, float32, float64:
				prop = fmt.Sprintf("invert(%v%%)", v)
			case value.Value:
				prop = fmt.Sprintf("invert(%s)", v.Value())
			}
		}

		return &Properties{
			string(filterProp): prop,
		}
	}
}

func Saturate(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("saturate(%v%%)", v)
		case value.Value:
			prop = fmt.Sprintf("saturate(%s)", v.Value())
		}

		return &Properties{
			string(filterProp): prop,
		}
	}
}

func Sepia(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string

		if len(val) <= 0 {
			prop = "sepia(100%)"
		} else {
			switch v := val[0].(type) {
			case int, float32, float64:
				prop = fmt.Sprintf("sepia(%v%%)", v)
			case value.Value:
				prop = fmt.Sprintf("sepia(%s)", v.Value())
			}
		}

		return &Properties{
			string(filterProp): prop,
		}
	}
}
