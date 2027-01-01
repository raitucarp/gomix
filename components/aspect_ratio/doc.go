// Package aspect_ratio renders AspectRatio: a frame that keeps a width to
// height ratio, with its child (an image, a video, a map) filling it.
//
//	AspectRatio(
//		Img().Src("/harbour.jpg").Alt("The harbour at dawn"),
//	).RatioWide()
package aspect_ratio

//gomix:alias AspectRatio

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
