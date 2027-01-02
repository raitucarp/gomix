package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

func ScrollM(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginProp): prop,
		}
	}
}

func ScrollMx(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginInlineProp): prop,
		}
	}
}

func ScrollMy(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginBlockProp): prop,
		}
	}
}

func ScrollMs(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginInlineStartProp): prop,
		}
	}
}

func ScrollMe(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginInlineEndProp): prop,
		}
	}
}

func ScrollMt(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginTopProp): prop,
		}
	}
}

func ScrollMr(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginRightProp): prop,
		}
	}
}

func ScrollMb(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginBottomProp): prop,
		}
	}
}

func ScrollMl(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var prop string
		switch v := val.(type) {
		case int, float32, float64:
			prop = fmt.Sprintf("calc(var(--spacing) * %v)", v)
		case value.Value:
			prop = v.Value()
		}
		return &Properties{
			string(scrollMarginLeftProp): prop,
		}
	}
}

// ScrollMPx sets the scroll margin to one pixel.
func ScrollMPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginProp): "1px",
		}
	}
}

// NegScrollMPx sets the scroll margin to minus one pixel.
func NegScrollMPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginProp): "-1px",
		}
	}
}

// ScrollMxPx sets the inline scroll margin to one pixel.
func ScrollMxPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginInlineProp): "1px",
		}
	}
}

// NegScrollMxPx sets the inline scroll margin to minus one pixel.
func NegScrollMxPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginInlineProp): "-1px",
		}
	}
}

// ScrollMyPx sets the block scroll margin to one pixel.
func ScrollMyPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginBlockProp): "1px",
		}
	}
}

// NegScrollMyPx sets the block scroll margin to minus one pixel.
func NegScrollMyPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginBlockProp): "-1px",
		}
	}
}

// ScrollMsPx sets the inline-start scroll margin to one pixel.
func ScrollMsPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginInlineStartProp): "1px",
		}
	}
}

// NegScrollMsPx sets the inline-start scroll margin to minus one pixel.
func NegScrollMsPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginInlineStartProp): "-1px",
		}
	}
}

// ScrollMePx sets the inline-end scroll margin to one pixel.
func ScrollMePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginInlineEndProp): "1px",
		}
	}
}

// NegScrollMePx sets the inline-end scroll margin to minus one pixel.
func NegScrollMePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginInlineEndProp): "-1px",
		}
	}
}

// ScrollMtPx sets the top scroll margin to one pixel.
func ScrollMtPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginTopProp): "1px",
		}
	}
}

// NegScrollMtPx sets the top scroll margin to minus one pixel.
func NegScrollMtPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginTopProp): "-1px",
		}
	}
}

// ScrollMrPx sets the right scroll margin to one pixel.
func ScrollMrPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginRightProp): "1px",
		}
	}
}

// NegScrollMrPx sets the right scroll margin to minus one pixel.
func NegScrollMrPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginRightProp): "-1px",
		}
	}
}

// ScrollMbPx sets the bottom scroll margin to one pixel.
func ScrollMbPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginBottomProp): "1px",
		}
	}
}

// NegScrollMbPx sets the bottom scroll margin to minus one pixel.
func NegScrollMbPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginBottomProp): "-1px",
		}
	}
}

// ScrollMlPx sets the left scroll margin to one pixel.
func ScrollMlPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginLeftProp): "1px",
		}
	}
}

// NegScrollMlPx sets the left scroll margin to minus one pixel.
func NegScrollMlPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scrollMarginLeftProp): "-1px",
		}
	}
}
