package gomix

import (
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// decorative reports whether a drawing is hidden from assistive
// technology and names nothing: it is aria-hidden, and has no role, label
// or title that would name it. Only such a drawing can leave the markup,
// since a mask in a stylesheet is never announced.
func decorative(drawing *html.Node) bool {
	if attributeOf(drawing, "aria-hidden") != "true" {
		return false
	}
	for _, key := range []string{"role", "aria-label", "aria-labelledby", "aria-describedby"} {
		if hasAttribute(drawing, key) {
			return false
		}
	}
	for child := drawing.FirstChild; child != nil; child = child.NextSibling {
		if isElement(child, atom.Title) || isElement(child, atom.Desc) {
			return false
		}
	}
	return true
}

// keptInPlace reports whether a drawing drawn in place keeps attribute on
// its span: its classes, id, inline style and data attributes, which
// components and the page's styles use, but not the marks of the drawing
// itself, which the stylesheet now holds, nor the component marks a
// decorative drawing no longer needs.
func keptInPlace(attribute html.Attribute) bool {
	if attribute.Namespace != "" {
		return false
	}
	switch attribute.Key {
	case "class", "id", "style":
		return true
	case "data-scope", "data-part":
		return false
	}
	return len(attribute.Key) > len(dataAttributePrefix) && attribute.Key[:len(dataAttributePrefix)] == dataAttributePrefix
}

// dataAttributePrefix starts the name of every data attribute.
const dataAttributePrefix = "data-"
