package image

// Fit is how a picture fills its frame when their shapes differ.
type Fit string

const (
	// FitCover fills the frame, cropping the picture.
	FitCover Fit = "cover"
	// FitContain shows the whole picture, leaving space around it.
	FitContain Fit = "contain"
	// FitFill stretches the picture to the frame.
	FitFill Fit = "fill"
	// FitNone keeps the picture's own size, cropping it.
	FitNone Fit = "none"
	// FitScaleDown shrinks the picture to fit, but never enlarges it.
	FitScaleDown Fit = "scale-down"
)
