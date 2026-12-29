package styles

func ScaleNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scaleProp): "none",
		}
	}
}

// Scale resizes an element on both axes, as a percentage for a number:
// Scale(50) is scale-50 and Scale(-50) mirrors it.
func Scale(val any) ApplyProp {
	factor := percentageOf(val)
	return setAxes(scaleProp, scaleXY, map[Prop]string{
		scaleXProp: factor,
		scaleYProp: factor,
		scaleZProp: factor,
	})
}

// ScaleX resizes an element horizontally, as a percentage for a number.
func ScaleX(val any) ApplyProp {
	return setAxes(scaleProp, scaleXY, map[Prop]string{scaleXProp: percentageOf(val)})
}

// ScaleY resizes an element vertically, as a percentage for a number.
func ScaleY(val any) ApplyProp {
	return setAxes(scaleProp, scaleXY, map[Prop]string{scaleYProp: percentageOf(val)})
}

// ScaleZ resizes an element along the axis facing the viewer, as a
// percentage for a number.
func ScaleZ(val any) ApplyProp {
	return setAxes(scaleProp, scaleXYZ, map[Prop]string{scaleZProp: percentageOf(val)})
}

// Scale3d applies the scale of all three axes.
func Scale3d() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(scaleProp): scaleXYZ,
		}
	}
}
