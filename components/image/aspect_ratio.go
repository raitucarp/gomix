package image

// AspectRatio is the width-to-height ratio of an image's frame.
type AspectRatio string

const (
	AspectRatioSquare    AspectRatio = "1/1"
	AspectRatioPortrait  AspectRatio = "3/4"
	AspectRatioLandscape AspectRatio = "4/3"
	AspectRatioVideo     AspectRatio = "16/9"
	AspectRatioWide      AspectRatio = "21/9"
)
