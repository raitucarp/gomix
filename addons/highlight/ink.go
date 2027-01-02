package highlight

import "github.com/alecthomas/chroma/v3"

// inkOf is the colour a style draws plain code in: its text colour. A style
// that leaves it unset, as GitHub's light style does, still paints its plain
// code in one colour, which it gives its background entry or its
// punctuation instead; that colour is the ink then. It is unset when the
// style names none of them, and the code takes the colour of the text
// around it.
func inkOf(style *chroma.Style) chroma.Colour {
	return firstSet(style.Get(chroma.Text).Colour, style.Get(chroma.Background).Colour, style.Get(chroma.Punctuation).Colour)
}
