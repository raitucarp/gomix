package socialcard

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// The card's layout, in pixels of a card 1200 wide; other sizes scale it.
const (
	layoutWidth       = 1200.0
	margin            = 72.0
	wordsWidth        = 620.0
	pictureGap        = 48.0
	stripeHeight      = 14.0
	eyebrowSize       = 26.0
	titleSize         = 64.0
	smallestTitleSize = 48.0
	descriptionSize   = 28.0
	signatureSize     = 28.0
	titleLines        = 3
	descriptionLines  = 3
	// largestEnlargement is the most a picture is enlarged, past which a
	// small one turns blurred.
	largestEnlargement = 2.5
)

// Image draws the card.
func Image(card Content, style Style) (*image.RGBA, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, style.Width, style.Height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(style.Background), image.Point{}, draw.Src)
	scale := float64(style.Width) / layoutWidth
	pixels := func(length float64) int { return int(length * scale) }

	drawStripe(canvas, style.Stripe, pixels(stripeHeight))
	if card.Picture != nil {
		left := pixels(margin + wordsWidth + pictureGap)
		box := image.Rect(left, pixels(margin), style.Width-pixels(margin), style.Height-pixels(margin+stripeHeight))
		drawFitted(canvas, trimmed(card.Picture), box)
	}

	width := pixels(wordsWidth)
	if card.Picture == nil {
		width = style.Width - 2*pixels(margin)
	}
	writer := textWriter{canvas: canvas, left: pixels(margin), top: pixels(margin)}
	if card.Eyebrow != "" {
		if err := writer.write(bold, eyebrowSize*scale, strings.ToUpper(card.Eyebrow), style.Accent, width, 1); err != nil {
			return nil, err
		}
		writer.top += pixels(18)
	}
	if err := writer.writeShrinking(bold, titleSize*scale, smallestTitleSize*scale, card.Title, style.Ink, width, titleLines); err != nil {
		return nil, err
	}
	if card.Description != "" {
		writer.top += pixels(24)
		if err := writer.write(regular, descriptionSize*scale, card.Description, style.SoftInk, width, descriptionLines); err != nil {
			return nil, err
		}
	}
	if card.SiteName != "" || card.Address != "" {
		signature := textWriter{canvas: canvas, left: pixels(margin), top: style.Height - pixels(margin+stripeHeight) - pixels(signatureSize)}
		if err := signature.signature(card, style, signatureSize*scale, width); err != nil {
			return nil, err
		}
	}
	return canvas, nil
}

// Jpeg draws the card as a JPEG, small even with a picture on it.
func Jpeg(card Content, style Style) ([]byte, error) {
	canvas, err := Image(card, style)
	if err != nil {
		return nil, err
	}
	var encoded bytes.Buffer
	err = jpeg.Encode(&encoded, canvas, &jpeg.Options{Quality: style.JpegQuality})
	return encoded.Bytes(), err
}

// Png draws the card as a PNG, sharp at every edge.
func Png(card Content, style Style) ([]byte, error) {
	canvas, err := Image(card, style)
	if err != nil {
		return nil, err
	}
	var encoded bytes.Buffer
	err = png.Encode(&encoded, canvas)
	return encoded.Bytes(), err
}

// textWriter writes lines down the card from its top.
type textWriter struct {
	canvas *image.RGBA
	left   int
	top    int
}

// write sets text in lines, moving the writer below them.
func (writer *textWriter) write(typeface typeface, size float64, text string, ink color.Color, width int, limit int) error {
	face, err := typeface.face(size)
	if err != nil {
		return err
	}
	broken, _ := lines(face, text, width, limit)
	writer.setLines(face, broken, ink)
	return nil
}

// writeShrinking sets text at the largest size, down to smallest, at which
// it fits in limit lines.
func (writer *textWriter) writeShrinking(typeface typeface, size float64, smallest float64, text string, ink color.Color, width int, limit int) error {
	for ; ; size -= 4 {
		face, err := typeface.face(size)
		if err != nil {
			return err
		}
		broken, fitted := lines(face, text, width, limit)
		if fitted || size-4 < smallest {
			writer.setLines(face, broken, ink)
			return nil
		}
	}
}

// setLines draws lines one below another, each a line height apart.
func (writer *textWriter) setLines(face font.Face, broken []string, ink color.Color) {
	metrics := face.Metrics()
	height := (metrics.Height * 6 / 5).Ceil()
	for _, line := range broken {
		drawer := font.Drawer{Dst: writer.canvas, Src: image.NewUniform(ink), Face: face, Dot: fixed.P(writer.left, writer.top+metrics.Ascent.Ceil())}
		drawer.DrawString(line)
		writer.top += height
	}
}

// signature writes the site's name, then its address in the softer ink.
func (writer *textWriter) signature(card Content, style Style, size float64, width int) error {
	nameFace, err := bold.face(size)
	if err != nil {
		return err
	}
	addressFace, err := regular.face(size * 0.85)
	if err != nil {
		return err
	}
	baseline := writer.top + nameFace.Metrics().Ascent.Ceil()
	drawer := font.Drawer{Dst: writer.canvas, Src: image.NewUniform(style.Ink), Face: nameFace, Dot: fixed.P(writer.left, baseline)}
	drawer.DrawString(card.SiteName)
	if card.Address != "" {
		if card.SiteName != "" {
			drawer.Dot.X += fixed.I(int(size * 0.6))
		}
		drawer.Src, drawer.Face = image.NewUniform(style.SoftInk), addressFace
		drawer.DrawString(shortened(addressFace, card.Address, fixed.I(writer.left+width)-drawer.Dot.X))
	}
	return nil
}

// drawStripe paints the stripe along the card's foot, blending its
// colours from left to right.
func drawStripe(canvas *image.RGBA, stops []color.Color, height int) {
	if len(stops) == 0 || height <= 0 {
		return
	}
	bounds := canvas.Bounds()
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		shade := blend(stops, float64(x-bounds.Min.X)/float64(max(bounds.Dx()-1, 1)))
		for y := bounds.Max.Y - height; y < bounds.Max.Y; y++ {
			canvas.Set(x, y, shade)
		}
	}
}

// blend is the colour at along, from 0 to 1, of the stops spread evenly.
func blend(stops []color.Color, along float64) color.Color {
	if len(stops) == 1 {
		return stops[0]
	}
	position := along * float64(len(stops)-1)
	index := min(int(position), len(stops)-2)
	part := position - float64(index)
	from, to := color.RGBAModel.Convert(stops[index]).(color.RGBA), color.RGBAModel.Convert(stops[index+1]).(color.RGBA)
	mix := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*part + 0.5) }
	return color.RGBA{mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), mix(from.A, to.A)}
}

// drawFitted scales picture to the largest size that fits box, keeping
// its shape, and centres it there.
func drawFitted(canvas *image.RGBA, picture image.Image, box image.Rectangle) {
	source := picture.Bounds()
	if source.Empty() || box.Empty() {
		return
	}
	scale := min(float64(box.Dx())/float64(source.Dx()), float64(box.Dy())/float64(source.Dy()), largestEnlargement)
	width, height := int(float64(source.Dx())*scale), int(float64(source.Dy())*scale)
	left, top := box.Min.X+(box.Dx()-width)/2, box.Min.Y+(box.Dy()-height)/2
	draw.CatmullRom.Scale(canvas, image.Rect(left, top, left+width, top+height), picture, source, draw.Over, nil)
}
