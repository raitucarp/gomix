package styles

// BorderSpacing sets the space between table cell borders on both axes; a
// number is a step of the spacing scale.
func BorderSpacing(spacing any) ApplyProp {
	distance := spacingOf(spacing)
	return setAxes(borderSpacing, borderSpacingXY, map[Prop]string{
		borderSpacingXProp: distance,
		borderSpacingYProp: distance,
	})
}

// BorderSpacingX sets the horizontal space between table cell borders.
func BorderSpacingX(spacing any) ApplyProp {
	return setAxes(borderSpacing, borderSpacingXY, map[Prop]string{borderSpacingXProp: spacingOf(spacing)})
}

// BorderSpacingY sets the vertical space between table cell borders.
func BorderSpacingY(spacing any) ApplyProp {
	return setAxes(borderSpacing, borderSpacingXY, map[Prop]string{borderSpacingYProp: spacingOf(spacing)})
}

// BorderSpacingPx sets a one-pixel space between table cell borders on
// both axes.
func BorderSpacingPx() ApplyProp {
	return setAxes(borderSpacing, borderSpacingXY, map[Prop]string{
		borderSpacingXProp: "1px",
		borderSpacingYProp: "1px",
	})
}

// BorderSpacingXPx sets a one-pixel horizontal space between table cell
// borders.
func BorderSpacingXPx() ApplyProp {
	return setAxes(borderSpacing, borderSpacingXY, map[Prop]string{borderSpacingXProp: "1px"})
}

// BorderSpacingYPx sets a one-pixel vertical space between table cell
// borders.
func BorderSpacingYPx() ApplyProp {
	return setAxes(borderSpacing, borderSpacingXY, map[Prop]string{borderSpacingYProp: "1px"})
}
