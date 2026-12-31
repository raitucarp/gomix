package socialcard

import (
	"image"
	"image/color"
)

// The share of each side of a picture left out when looking for what is
// drawn on it, where a frame line or a neighbour's edge may sit, and how
// far a colour must stand from the background to count as drawn.
const (
	trimEdge      = 0.04
	trimDistance  = 40
	trimMinAlpha  = 24
	trimHeadspace = 0.06
)

// trimmed is the part of picture something is drawn on: its margins of
// background, the colour of its corner, are cut away, so the drawing
// fills the space it is fitted to. A picture with nothing drawn on it is
// kept whole.
func trimmed(picture image.Image) image.Image {
	bounds := picture.Bounds()
	edgeX, edgeY := int(float64(bounds.Dx())*trimEdge), int(float64(bounds.Dy())*trimEdge)
	inner := image.Rect(bounds.Min.X+edgeX, bounds.Min.Y+edgeY, bounds.Max.X-edgeX, bounds.Max.Y-edgeY)
	background := color.NRGBAModel.Convert(picture.At(inner.Min.X, inner.Min.Y)).(color.NRGBA)
	drawn := image.Rectangle{}
	for y := inner.Min.Y; y < inner.Max.Y; y++ {
		for x := inner.Min.X; x < inner.Max.X; x++ {
			if isDrawn(color.NRGBAModel.Convert(picture.At(x, y)).(color.NRGBA), background) {
				drawn = drawn.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	cut, ok := picture.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if drawn.Empty() || !ok {
		return picture
	}
	// A little room around the drawing, so its edges do not touch the box.
	room := int(float64(max(drawn.Dx(), drawn.Dy())) * trimHeadspace)
	return cut.SubImage(drawn.Inset(-room).Intersect(bounds))
}

// isDrawn reports whether a pixel stands out from the background.
func isDrawn(pixel color.NRGBA, background color.NRGBA) bool {
	if pixel.A < trimMinAlpha {
		return false
	}
	if background.A < trimMinAlpha {
		return true
	}
	distance := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return distance(pixel.R, background.R)+distance(pixel.G, background.G)+distance(pixel.B, background.B) > trimDistance
}
