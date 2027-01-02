package styles

import (
	"github.com/raitucarp/gomix/value"
)

func Mask(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskImageProp): val.Value(),
		}
	}
}

func MaskNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskImageProp): "none",
		}
	}
}

// MaskLinear masks the element with a linear gradient at an angle in
// degrees: MaskLinear(-45) is -mask-linear-45.
func MaskLinear(degree int) ApplyProp {
	return setMaskAngle(maskLinearGradient, maskLinearPositionProp, degreesOf(degree))
}

// MaskLinearFrom sets where the linear mask gradient starts to fade, or
// given a colour, the colour it fades from.
func MaskLinearFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskLinearGradient)
}

// MaskLinearTo sets where the linear mask gradient ends its fade, or given
// a colour, the colour it fades to.
func MaskLinearTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskLinearGradient)
}

// MaskTopFrom sets where the mask fading towards the top starts, or given a
// colour, the colour it fades from.
func MaskTopFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskTopGradient)
}

// MaskTopTo sets where the mask fading towards the top ends, or given a
// colour, the colour it fades to.
func MaskTopTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskTopGradient)
}

// MaskRightFrom sets where the mask fading towards the right starts, or
// given a colour, the colour it fades from.
func MaskRightFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskRightGradient)
}

// MaskRightTo sets where the mask fading towards the right ends, or given a
// colour, the colour it fades to.
func MaskRightTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskRightGradient)
}

// MaskBottomFrom sets where the mask fading towards the bottom starts, or
// given a colour, the colour it fades from.
func MaskBottomFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskBottomGradient)
}

// MaskBottomTo sets where the mask fading towards the bottom ends, or given
// a colour, the colour it fades to.
func MaskBottomTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskBottomGradient)
}

// MaskLeftFrom sets where the mask fading towards the left starts, or given
// a colour, the colour it fades from.
func MaskLeftFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskLeftGradient)
}

// MaskLeftTo sets where the mask fading towards the left ends, or given a
// colour, the colour it fades to.
func MaskLeftTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskLeftGradient)
}

// MaskYFrom sets where the masks fading towards the top and the bottom
// start, or given a colour, the colour they fade from.
func MaskYFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskTopGradient, maskBottomGradient)
}

// MaskYTo sets where the masks fading towards the top and the bottom end,
// or given a colour, the colour they fade to.
func MaskYTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskTopGradient, maskBottomGradient)
}

// MaskXFrom sets where the masks fading towards the right and the left
// start, or given a colour, the colour they fade from.
func MaskXFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskRightGradient, maskLeftGradient)
}

// MaskXTo sets where the masks fading towards the right and the left end,
// or given a colour, the colour they fade to.
func MaskXTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskRightGradient, maskLeftGradient)
}

// MaskRadial without a value masks the element with a radial gradient
// built from the mask-radial variables, each defaulting as in CSS. With a
// value it sets the size of that gradient: a number is a step of the
// spacing scale, two values are the horizontal and vertical radii. A
// literal or custom property is used as the whole mask image.
func MaskRadial(val ...any) ApplyProp {
	return func(s *Style) StyleProp {
		switch {
		case len(val) == 0:
			return &Properties{string(maskImageProp): maskRadialGradient.image(s)}
		case len(val) >= 2:
			return &Properties{
				string(maskRadialSizeProp): spacingOf(val[0]) + " " + spacingOf(val[1]),
			}
		}
		switch image := val[0].(type) {
		case *value.LiteralValue:
			return &Properties{string(maskImageProp): image.Value()}
		case *value.CustomProperty:
			return &Properties{string(maskImageProp): image.Value()}
		}
		return &Properties{string(maskRadialSizeProp): spacingOf(val[0])}
	}
}

// MaskRadialFrom sets where the radial mask gradient starts to fade, or
// given a colour, the colour it fades from.
func MaskRadialFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskRadialGradient)
}

// MaskRadialTo sets where the radial mask gradient ends its fade, or given
// a colour, the colour it fades to.
func MaskRadialTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskRadialGradient)
}

func MaskCircle() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialShapeProp): "circle",
		}
	}
}
func MaskEllipse() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialShapeProp): "ellipse",
		}
	}
}
func MaskRadialClosestCorner() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialSizeProp): "closest-corner",
		}
	}
}
func MaskRadialClosestSide() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialSizeProp): "closest-side",
		}
	}
}
func MaskRadialFarthestCorner() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialSizeProp): "farthest-corner",
		}
	}
}
func MaskRadialFarthestSide() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialSizeProp): "farthest-side",
		}
	}
}
func MaskRadialAtTopLeft() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "top left",
		}
	}
}
func MaskRadialAtTop() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "top",
		}
	}
}
func MaskRadialAtTopRight() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "top right",
		}
	}
}
func MaskRadialAtLeft() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "left",
		}
	}
}
func MaskRadialAtCenter() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "center",
		}
	}
}
func MaskRadialAtRight() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "right",
		}
	}
}
func MaskRadialAtBottomLeft() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "bottom left",
		}
	}
}
func MaskRadialAtBottom() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "bottom",
		}
	}
}
func MaskRadialAtBottomRight() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(maskRadialPositionProp): "bottom right",
		}
	}
}

// MaskConic masks the element with a conic gradient starting at an angle
// in degrees: MaskConic(-45) is -mask-conic-45.
func MaskConic(number float64) ApplyProp {
	return setMaskAngle(maskConicGradient, maskConicPositionProp, degreesOf(number))
}

// MaskConicFrom sets where the conic mask gradient starts to fade, or given
// a colour, the colour it fades from.
func MaskConicFrom(val any) ApplyProp {
	return setMaskStop(maskFrom, val, maskConicGradient)
}

// MaskConicTo sets where the conic mask gradient ends its fade, or given a
// colour, the colour it fades to.
func MaskConicTo(val any) ApplyProp {
	return setMaskStop(maskTo, val, maskConicGradient)
}
