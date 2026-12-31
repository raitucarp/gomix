package socialcard

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func TestCardIsDrawnAtItsSize(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for index := range picture.Pix {
		picture.Pix[index] = 0xff
	}
	data, err := Jpeg(Content{
		Eyebrow:     "Guides",
		Title:       "Themes, palettes and the tokens every component reads from",
		Description: "Pick a palette, set the fonts and let every component follow.",
		SiteName:    "gomix",
		Address:     "gomix.example",
		Picture:     picture,
	}, Standard())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 1200 || decoded.Bounds().Dy() != 630 {
		t.Fatalf("size = %v", decoded.Bounds())
	}
	if !inked(decoded, image.Rect(72, 72, 692, 300)) {
		t.Error("the title was not drawn")
	}
}

// inked reports whether any pixel in area is much darker than the
// background.
func inked(picture image.Image, area image.Rectangle) bool {
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if gray := color.GrayModel.Convert(picture.At(x, y)).(color.Gray); gray.Y < 100 {
				return true
			}
		}
	}
	return false
}

func TestLinesEndShortWithAnEllipsis(t *testing.T) {
	parsed, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 20, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	broken, fitted := lines(face, "one two three four five six seven eight nine ten eleven twelve", 120, 2)
	if fitted || len(broken) != 2 || broken[1][len(broken[1])-len(ellipsis):] != ellipsis {
		t.Errorf("lines = %q, fitted %v", broken, fitted)
	}
	if broken, fitted := lines(face, "short", 120, 2); !fitted || len(broken) != 1 {
		t.Errorf("a short text = %q, fitted %v", broken, fitted)
	}
}

func TestTrimmedCutsTheMargins(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for index := range picture.Pix {
		picture.Pix[index] = 0xff
	}
	for y := 40; y < 60; y++ {
		for x := 80; x < 120; x++ {
			picture.Set(x, y, color.Black)
		}
	}
	// A frame line along the foot, inside the edge left out.
	for x := 0; x < 200; x++ {
		picture.Set(x, 99, color.Black)
	}
	bounds := trimmed(picture).Bounds()
	if bounds.Dx() > 50 || bounds.Dy() > 30 || !bounds.Overlaps(image.Rect(80, 40, 120, 60)) {
		t.Errorf("trimmed to %v", bounds)
	}
}
