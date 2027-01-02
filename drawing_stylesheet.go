package gomix

import (
	"github.com/raitucarp/gomix/components"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// drawFromStylesheet draws the drawings under root that ask for it with
// components.StylesheetDrawingAttribute from the stylesheet instead of the
// markup, and returns the stylesheet that draws them, or "" when none
// does. Each drawing goes into the stylesheet once, as a mask painted in
// the colour of the text, so it follows the text colour, a hover and dark
// mode; the markup keeps only a class.
//
// A drawing in place becomes an empty span with the drawing's classes and
// data attributes, so a component styling it by class still sizes and
// colours it. A drawing before its parent leaves no element: its parent
// takes the class and shows the drawing as its ::before, when the drawing
// is the first thing in it; otherwise it is drawn in place.
//
// Only a decorative drawing in one colour can be drawn this way. A drawing
// that is named to assistive technology, or that has colours of its own,
// such as a multicoloured icon, keeps its markup, since a mask would lose
// its name or its colours; so does one with parts a data address cannot
// hold, such as a link or an image.
func drawFromStylesheet(root *html.Node) string {
	var marked []*html.Node
	for node := range root.Descendants() {
		if isElement(node, atom.Svg) && hasAttribute(node, components.StylesheetDrawingAttribute) {
			marked = append(marked, node)
		}
	}
	if len(marked) == 0 {
		return ""
	}
	drawings := newDrawingStylesheet()
	for _, drawing := range marked {
		place := components.StylesheetDrawingPlace(attributeOf(drawing, components.StylesheetDrawingAttribute))
		removeAttribute(drawing, components.StylesheetDrawingAttribute)
		if !decorative(drawing) || !inOneColour(drawing) {
			continue
		}
		address, drawable := drawingAddress(drawing)
		if !drawable {
			continue
		}
		hash := drawingHash(address)
		if place == components.StylesheetDrawingBeforeParent && drawBeforeParent(drawing, drawingBeforeClassPrefix+hash) {
			drawings.add(hash, address, components.StylesheetDrawingBeforeParent)
			continue
		}
		drawInPlace(drawing, drawingClassPrefix+hash)
		drawings.add(hash, address, components.StylesheetDrawingInPlace)
	}
	return drawings.stylesheet()
}

// drawBeforeParent gives the drawing's parent class and removes the
// drawing, when the drawing is the first thing in its parent and the
// parent shows no other drawing before it. It reports whether it did.
func drawBeforeParent(drawing *html.Node, class string) bool {
	parent := drawing.Parent
	if parent == nil || parent.Type != html.ElementNode || insideDrawing(drawing) {
		return false
	}
	for sibling := drawing.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == html.ElementNode || (sibling.Type == html.TextNode && !blank(sibling.Data)) {
			return false
		}
	}
	if hasClassWithPrefix(parent, drawingBeforeClassPrefix) {
		return false
	}
	addClass(parent, class)
	parent.RemoveChild(drawing)
	return true
}

// drawInPlace replaces the drawing with an empty span that keeps its
// class, id, style and data attributes, except the component marks a
// decorative drawing no longer needs, and takes class.
func drawInPlace(drawing *html.Node, class string) {
	span := &html.Node{Type: html.ElementNode, Data: atom.Span.String(), DataAtom: atom.Span}
	for _, attribute := range drawing.Attr {
		if keptInPlace(attribute) {
			span.Attr = append(span.Attr, attribute)
		}
	}
	addClass(span, class)
	drawing.Parent.InsertBefore(span, drawing)
	drawing.Parent.RemoveChild(drawing)
}
