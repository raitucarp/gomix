package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

func ScrollP(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingProp): prop,
		}
	}
}

func ScrollPx(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingInlineProp): prop,
		}
	}
}

func ScrollPy(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingBlockProp): prop,
		}
	}
}

func ScrollPs(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingInlineStartProp): prop,
		}
	}
}

func ScrollPe(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingInlineEndProp): prop,
		}
	}
}

func ScrollPt(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingTopProp): prop,
		}
	}
}

func ScrollPr(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingRightProp): prop,
		}
	}
}

func ScrollPb(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingBottomProp): prop,
		}
	}
}

func ScrollPl(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollPaddingLeftProp): prop,
		}
	}
}

// ScrollPPx sets the scroll padding to one pixel.
func ScrollPPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingProp): "1px",
		}
	}
}

// ScrollPxPx sets the inline scroll padding to one pixel.
func ScrollPxPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingInlineProp): "1px",
		}
	}
}

// ScrollPyPx sets the block scroll padding to one pixel.
func ScrollPyPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingBlockProp): "1px",
		}
	}
}

// ScrollPsPx sets the inline-start scroll padding to one pixel.
func ScrollPsPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingInlineStartProp): "1px",
		}
	}
}

// ScrollPePx sets the inline-end scroll padding to one pixel.
func ScrollPePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingInlineEndProp): "1px",
		}
	}
}

// ScrollPtPx sets the top scroll padding to one pixel.
func ScrollPtPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingTopProp): "1px",
		}
	}
}

// ScrollPrPx sets the right scroll padding to one pixel.
func ScrollPrPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingRightProp): "1px",
		}
	}
}

// ScrollPbPx sets the bottom scroll padding to one pixel.
func ScrollPbPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingBottomProp): "1px",
		}
	}
}

// ScrollPlPx sets the left scroll padding to one pixel.
func ScrollPlPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollPaddingLeftProp): "1px",
		}
	}
}
