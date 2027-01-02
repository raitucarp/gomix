package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/value"
)

// maskGradient is a gradient of the mask utilities, named as its custom
// properties are: the stops of mask-top are read from --mask-top-from,
// --mask-top-to and their colours, and the gradient is kept in --mask-top.
// Its From and To utilities each set one stop and the gradient, so the two
// combine in any order. A stop not set is black at 0% or transparent at
// 100%, as in Tailwind CSS. Every mask utility draws all the gradients as
// layers of the mask, intersected, so several sides, and a linear, a radial
// and a conic gradient, combine in any order too; a gradient not set is a
// layer that hides nothing. The properties are registered in the utility
// base, so an element never takes its parent's stops or gradients.
type maskGradient string

const (
	maskLinearGradient maskGradient = "mask-linear"
	maskTopGradient    maskGradient = "mask-top"
	maskRightGradient  maskGradient = "mask-right"
	maskBottomGradient maskGradient = "mask-bottom"
	maskLeftGradient   maskGradient = "mask-left"
	maskRadialGradient maskGradient = "mask-radial"
	maskConicGradient  maskGradient = "mask-conic"
)

// maskGradients are the gradients of the mask, in the order of its layers.
var maskGradients = []maskGradient{
	maskLinearGradient, maskTopGradient, maskRightGradient, maskBottomGradient,
	maskLeftGradient, maskRadialGradient, maskConicGradient,
}

// maskLayerNotSet is the layer of a gradient not set: opaque everywhere,
// so intersecting it hides nothing.
const maskLayerNotSet = "linear-gradient(#fff, #fff)"

// maskStop is the end of a mask gradient a utility sets.
type maskStop string

const (
	maskFrom maskStop = "from"
	maskTo   maskStop = "to"
)

// position names the variable holding where the stop is.
func (gradient maskGradient) position(s *Style, stop maskStop) string {
	return s.theme.VarKey(themeCustom, string(gradient)+"-"+string(stop))
}

// color names the variable holding the colour of the stop.
func (gradient maskGradient) color(s *Style, stop maskStop) string {
	return s.theme.VarKey(themeCustom, string(gradient)+"-"+string(stop)+"-color")
}

// stops reads the two stops of the gradient, each with its default.
func (gradient maskGradient) stops(s *Style) string {
	return fmt.Sprintf("var(%s, black) var(%s, 0%%), var(%s, transparent) var(%s, 100%%)",
		gradient.color(s, maskFrom), gradient.position(s, maskFrom),
		gradient.color(s, maskTo), gradient.position(s, maskTo),
	)
}

// image writes the gradient with its stops.
func (gradient maskGradient) image(s *Style) string {
	switch gradient {
	case maskLinearGradient:
		return fmt.Sprintf("linear-gradient(var(%s, 0deg), %s)", maskLinearPositionProp, gradient.stops(s))
	case maskTopGradient:
		return "linear-gradient(to top, " + gradient.stops(s) + ")"
	case maskRightGradient:
		return "linear-gradient(to right, " + gradient.stops(s) + ")"
	case maskBottomGradient:
		return "linear-gradient(to bottom, " + gradient.stops(s) + ")"
	case maskLeftGradient:
		return "linear-gradient(to left, " + gradient.stops(s) + ")"
	case maskRadialGradient:
		return fmt.Sprintf("radial-gradient(var(%s, ellipse) var(%s, farthest-corner) at var(%s, center), %s)",
			maskRadialShapeProp, maskRadialSizeProp, maskRadialPositionProp, gradient.stops(s))
	case maskConicGradient:
		return fmt.Sprintf("conic-gradient(from var(%s, 0deg), %s)", maskConicPositionProp, gradient.stops(s))
	}
	return ""
}

// layer names the variable holding the gradient.
func (gradient maskGradient) layer(s *Style) string {
	return s.theme.VarKey(themeCustom, string(gradient))
}

// maskLayers reads every gradient of the mask, each a layer of the mask
// image.
func maskLayers(s *Style) string {
	layers := make([]string, len(maskGradients))
	for index, gradient := range maskGradients {
		layers[index] = fmt.Sprintf("var(%s, %s)", gradient.layer(s), maskLayerNotSet)
	}
	return strings.Join(layers, ", ")
}

// drawMask sets each gradient to its image, and the mask to the layers of
// every gradient, intersected.
func drawMask(s *Style, properties Properties, gradients ...maskGradient) *Properties {
	for _, gradient := range gradients {
		properties[gradient.layer(s)] = gradient.image(s)
	}
	properties[string(maskImageProp)] = maskLayers(s)
	properties[string(maskCompositeProp)] = "intersect"
	return &properties
}

// setMaskStop sets val as the stop of each gradient, and draws the mask.
// A colour is the colour of the stop, a number a step of the spacing scale
// where it is, and any other value, such as a percentage, where it is.
func setMaskStop(stop maskStop, val any, gradients ...maskGradient) ApplyProp {
	return func(s *Style) StyleProp {
		properties := Properties{}
		for _, gradient := range gradients {
			switch color := val.(type) {
			case *value.RgbaColor, *value.HslaColor, *value.Hexcolor, *paletteColor:
				properties[gradient.color(s, stop)] = color.(value.Value).Value()
			default:
				properties[gradient.position(s, stop)] = spacingOf(val)
			}
		}
		return drawMask(s, properties, gradients...)
	}
}

// setMaskAngle sets the angle of a linear or conic mask gradient, and
// draws the mask.
func setMaskAngle(gradient maskGradient, angleProp Prop, angle string) ApplyProp {
	return func(s *Style) StyleProp {
		return drawMask(s, Properties{string(angleProp): angle}, gradient)
	}
}
