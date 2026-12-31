package googlefonts

import (
	"net/url"
	"strconv"
	"strings"
)

// googleapisUrl is the Google Fonts stylesheet service.
const googleapisUrl = "https://fonts.googleapis.com/css"

// googleFont loads one style of a family: the loader each UseGoogleFont
// function returns.
type googleFont struct {
	kind    googleFontKind
	bold    bool
	italic  bool
	display FontDisplay
	subsets []string
	weight  int
	weights []int
	text    string
}

// FamilyName is the family's name, as Google Fonts and CSS spell it.
func (f *googleFont) FamilyName() string {
	return string(f.kind)
}

// variant is the style the link asks for, after the family and a colon:
// a weight, bold, italic or both, or nothing for the regular style.
func (f *googleFont) variant() string {
	italic := ""
	if f.italic {
		italic = "italic"
	}
	switch {
	case len(f.weights) > 0:
		styles := make([]string, len(f.weights))
		for index, weight := range f.weights {
			styles[index] = strconv.Itoa(weight) + italic
		}
		return strings.Join(styles, ",")
	case f.weight > 0:
		return strconv.Itoa(f.weight) + italic
	case f.bold:
		return "bold" + italic
	default:
		return italic
	}
}

// queries are the link's query parameters.
func (f *googleFont) queries() url.Values {
	queryParams := url.Values{}

	family := f.FamilyName()
	if variant := f.variant(); variant != "" {
		family += ":" + variant
	}
	queryParams.Add("family", family)

	if f.display != "" {
		queryParams.Add("display", string(f.display))
	}
	if len(f.subsets) > 0 {
		queryParams.Add("subset", strings.Join(f.subsets, ","))
	}
	if f.text != "" {
		queryParams.Add("text", f.text)
	}
	return queryParams
}

// Link is the address of the family's stylesheet, for a link element.
func (f *googleFont) Link() string {
	return googleapisUrl + "?" + f.queries().Encode()
}

// Bold loads the bold style.
func (f *googleFont) Bold() *googleFont {
	f.bold = true
	return f
}

// Italic loads the italic style; with Bold or Weight, their italic.
func (f *googleFont) Italic() *googleFont {
	f.italic = true
	return f
}

// BoldItalic loads the bold italic style.
func (f *googleFont) BoldItalic() *googleFont {
	f.bold = true
	f.italic = true
	return f
}

// Subset limits the download to scripts, such as "latin" or "cyrillic".
func (f *googleFont) Subset(subsets ...string) *googleFont {
	f.subsets = subsets
	return f
}

// Weight loads one weight, such as 300 or 700; it wins over Bold.
func (f *googleFont) Weight(weight int) *googleFont {
	f.weight = weight
	return f
}

// Weights loads several weights with one link, such as 400, 600 and 700;
// it wins over Weight and Bold.
func (f *googleFont) Weights(weights ...int) *googleFont {
	f.weights = weights
	return f
}

// Text limits the download to the characters of text.
func (f *googleFont) Text(text string) *googleFont {
	f.text = text
	return f
}
