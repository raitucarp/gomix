package element

// AspectRatioAlignment is where a drawing's view box sits in its box when
// the two differ in shape: the x part names the side along the width, the
// y part the side along the height.
type AspectRatioAlignment string

const (
	// AspectRatioAlignmentNone stretches the view box to fill the box.
	AspectRatioAlignmentNone     AspectRatioAlignment = "none"
	AspectRatioAlignmentXMinYMin AspectRatioAlignment = "xMinYMin"
	AspectRatioAlignmentXMidYMin AspectRatioAlignment = "xMidYMin"
	AspectRatioAlignmentXMaxYMin AspectRatioAlignment = "xMaxYMin"
	AspectRatioAlignmentXMinYMid AspectRatioAlignment = "xMinYMid"
	// AspectRatioAlignmentXMidYMid centres the view box, as a drawing
	// without preserveAspectRatio does.
	AspectRatioAlignmentXMidYMid AspectRatioAlignment = "xMidYMid"
	AspectRatioAlignmentXMaxYMid AspectRatioAlignment = "xMaxYMid"
	AspectRatioAlignmentXMinYMax AspectRatioAlignment = "xMinYMax"
	AspectRatioAlignmentXMidYMax AspectRatioAlignment = "xMidYMax"
	AspectRatioAlignmentXMaxYMax AspectRatioAlignment = "xMaxYMax"
)

// AspectRatioFit is whether a drawing's view box fits inside its box or
// covers it, when the two differ in shape.
type AspectRatioFit string

const (
	// AspectRatioFitMeet shows the whole view box, leaving space around it.
	AspectRatioFitMeet AspectRatioFit = "meet"
	// AspectRatioFitSlice fills the box, cutting off what falls outside.
	AspectRatioFitSlice AspectRatioFit = "slice"
)
