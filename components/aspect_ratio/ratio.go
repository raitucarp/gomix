package aspect_ratio

// Ratio is a width divided by a height.
type Ratio float64

const (
	// RatioSquare is 1:1.
	RatioSquare Ratio = 1
	// RatioLandscape is 4:3, the default.
	RatioLandscape Ratio = 4.0 / 3
	// RatioPortrait is 3:4.
	RatioPortrait Ratio = 3.0 / 4
	// RatioWide is 16:9, for video.
	RatioWide Ratio = 16.0 / 9
	// RatioUltrawide is 21:9.
	RatioUltrawide Ratio = 21.0 / 9
	// RatioGolden is the golden ratio, about 1.618:1.
	RatioGolden Ratio = 1.618
)
