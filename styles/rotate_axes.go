package styles

// RotateX turns an element around its horizontal axis, in degrees for a
// number: RotateX(45) is rotate-x-45.
func RotateX(val any) ApplyProp {
	return setAxes(transformProp, transformFunctions, map[Prop]string{rotateXProp: "rotateX(" + degreesOf(val) + ")"})
}

// RotateY turns an element around its vertical axis, in degrees for a
// number.
func RotateY(val any) ApplyProp {
	return setAxes(transformProp, transformFunctions, map[Prop]string{rotateYProp: "rotateY(" + degreesOf(val) + ")"})
}

// RotateZ turns an element around the axis facing the viewer, in degrees
// for a number.
func RotateZ(val any) ApplyProp {
	return setAxes(transformProp, transformFunctions, map[Prop]string{rotateZProp: "rotateZ(" + degreesOf(val) + ")"})
}
