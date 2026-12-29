package styles

// Skew slants an element along both axes, in degrees for a number:
// Skew(3) is skew-3.
func Skew(val any) ApplyProp {
	angle := degreesOf(val)
	return setAxes(transformProp, transformFunctions, map[Prop]string{
		skewXProp: "skewX(" + angle + ")",
		skewYProp: "skewY(" + angle + ")",
	})
}

// SkewX slants an element along its horizontal axis, in degrees for a
// number.
func SkewX(val any) ApplyProp {
	return setAxes(transformProp, transformFunctions, map[Prop]string{skewXProp: "skewX(" + degreesOf(val) + ")"})
}

// SkewY slants an element along its vertical axis, in degrees for a
// number.
func SkewY(val any) ApplyProp {
	return setAxes(transformProp, transformFunctions, map[Prop]string{skewYProp: "skewY(" + degreesOf(val) + ")"})
}
