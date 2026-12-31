package socialcard

import (
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// typeface is one of the Go fonts, read once.
type typeface struct {
	data []byte
	read func() (*opentype.Font, error)
}

func newTypeface(data []byte) typeface {
	return typeface{data, sync.OnceValues(func() (*opentype.Font, error) { return opentype.Parse(data) })}
}

var (
	bold    = newTypeface(gobold.TTF)
	regular = newTypeface(goregular.TTF)
)

// face is the typeface at a size in pixels.
func (typeface typeface) face(size float64) (font.Face, error) {
	parsed, err := typeface.read()
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}
