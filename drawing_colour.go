package gomix

import (
	"strings"

	"golang.org/x/net/html"
)

// colourProperties are the properties of a drawing that paint with a
// colour.
var colourProperties = map[string]bool{
	"fill": true, "stroke": true, "color": true, "stop-color": true, "flood-color": true, "lighting-color": true,
}

// colourlessValues are the values of a colour property that bring no
// colour of the drawing's own: the text colour, nothing, or what the
// parent has.
var colourlessValues = map[string]bool{
	"": true, "none": true, "currentcolor": true, "inherit": true, "transparent": true,
}

// inOneColour reports whether a drawing paints only in the colour of the
// text: every fill, stroke and other colour it names, as an attribute or
// in an inline style, is currentColor or none. Such a drawing looks the
// same drawn as a mask painted in the text colour. A drawing with a
// colour of its own, such as a multicoloured icon or a white shape cut
// out of a filled one, does not; neither does one with a stylesheet of its
// own, whose colours are not read here.
func inOneColour(drawing *html.Node) bool {
	check := func(node *html.Node) bool {
		if node.Type != html.ElementNode {
			return true
		}
		if node.Data == "style" {
			return false
		}
		for _, attribute := range node.Attr {
			if colourProperties[attribute.Key] && !colourless(attribute.Val) {
				return false
			}
			if attribute.Key == "style" && !colourlessStyle(attribute.Val) {
				return false
			}
		}
		return true
	}
	if !check(drawing) {
		return false
	}
	for node := range drawing.Descendants() {
		if !check(node) {
			return false
		}
	}
	return true
}

// colourless reports whether a colour value brings no colour of its own.
func colourless(value string) bool {
	return colourlessValues[strings.ToLower(strings.TrimSpace(value))]
}

// colourlessStyle reports whether an inline style names no colour of its
// own.
func colourlessStyle(style string) bool {
	for declaration := range strings.SplitSeq(style, ";") {
		property, value, found := strings.Cut(declaration, ":")
		if found && colourProperties[strings.ToLower(strings.TrimSpace(property))] && !colourless(value) {
			return false
		}
	}
	return true
}
