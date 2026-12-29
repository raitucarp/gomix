// Package image renders a picture with a text alternative: Chakra UI's
// Image and Open UI's Image.
//
// The picture is a native img, loaded lazily unless Eager is set, inside
// a frame that takes the image's size, aspect ratio and shape. Fit chooses
// how the picture fills the frame. A fallback, such as a placeholder icon,
// shows when the picture fails to load.
//
//	Image("/photos/harbour.jpg", "Boats in the harbour at dusk").
//		AspectRatioWide().FitCover().ShapeRounded().Fallback()
package image

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
