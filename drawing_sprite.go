package gomix

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/raitucarp/gomix/internal/generatedname"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	// drawingIdPrefix starts the id of each drawing in a sprite, followed
	// by a hash of the drawing, so a drawing has one id in every sprite.
	drawingIdPrefix = "drawing-"
	// smallestSharedDrawing is the size below which a drawing is left
	// where it is: a reference to it would save little.
	smallestSharedDrawing = 96
	// svgNamespace and xlinkNamespace are the namespaces a sprite file
	// declares, as a drawing in a file of its own must.
	svgNamespace   = "http://www.w3.org/2000/svg"
	xlinkNamespace = "http://www.w3.org/1999/xlink"
)

// The elements of a drawing that the atom table, which names those of
// HTML, lacks.
const (
	svgDefinitions = "defs"
	svgGroup       = "g"
	svgSymbol      = "symbol"
	svgReference   = "use"
)

// drawingViewAttributes are the attributes of a drawing's svg element that
// map its coordinates to its box. A drawing whose size the page fixes
// gives them to its symbol in the sprite, which maps them the same way, so
// the page need not repeat them on every copy.
var drawingViewAttributes = []string{"viewBox", "preserveAspectRatio"}

// unsharedDrawingParts are the parts that keep a drawing where it is: a
// style or script belongs where it was written; a link, a foreign object
// and a reference would stop working, or find the wrong target, in a
// sprite; and an image's address would be read from the sprite's folder.
var unsharedDrawingParts = map[string]bool{
	atom.Style.String(): true, atom.Script.String(): true, atom.ForeignObject.String(): true,
	svgReference: true, atom.A.String(): true, atom.Image.String(): true,
}

// keptDrawingParts are the parts of a drawing that stay in the page when
// the rest of it moves to a sprite: its title and description name the
// drawing to assistive technology, which reads the page, not the sprite.
var keptDrawingParts = map[string]bool{atom.Title.String(): true, atom.Desc.String(): true}

// paintServerReference starts a reference to another part of a document,
// such as a gradient a shape is filled with. In a sprite it would look for
// that part in the sprite rather than the page.
const paintServerReference = "url("

// sharedDrawing is a drawing of the page that can be drawn from a sprite:
// its svg element, which stays in the page with its size, colour and
// labels; the parts that move; the attributes that move with them, those
// mapping its coordinates when the page fixes its size; and the markup of
// all those, which names the drawing.
type sharedDrawing struct {
	place  *html.Node
	parts  []*html.Node
	view   []html.Attribute
	markup string
}

// shareDrawings moves the drawings of a page into sprites, shared SVG files
// named by a hash of their contents, and has each drawing refer to its
// drawing there with <use>. The svg element stays in the page with its
// attributes, so the drawing keeps its size, takes the colour of the text
// around it, and keeps its labels or stays hidden from assistive
// technology as it was. A drawing whose width and height the page sets is
// a symbol in the sprite, holding its view box, which the page then leaves
// out.
//
// The drawings outside the page's main content, such as the icons of its
// header and navigation, go in one sprite, which every page with the same
// frame shares; those of its main content go in another, which the page
// shares with its copies in other languages. A browser loads each sprite
// once and keeps it, and a page repeats none of its drawings.
//
// A drawing whose parts carry an id, a class or data attributes stays where
// it is: the page's CSS and scripts may style or find those parts, and
// cannot reach into a sprite. So does one with a style, a script, a link,
// an image or a reference to another drawing, a small drawing, which a
// reference would barely shorten, and one holding a generated name, which
// the page numbers and a sprite shared by pages could not.
func shareDrawings(root *html.Node) {
	content := mainContent(root)
	var frame, page []sharedDrawing
	for node := range root.Descendants() {
		if !isElement(node, atom.Svg) || insideDrawing(node) {
			continue
		}
		drawing, shareable := sharedDrawingOf(node)
		if !shareable {
			continue
		}
		if content != nil && within(node, content) {
			page = append(page, drawing)
		} else {
			frame = append(frame, drawing)
		}
	}

	addresses := map[string]string{}
	writeSprite(frame, addresses)
	writeSprite(page, addresses)
	for _, drawing := range append(frame, page...) {
		drawing.refer(addresses[drawing.markup])
	}
}

// sharedDrawingOf returns the drawing of an svg element, and whether it
// can be drawn from a sprite.
func sharedDrawingOf(place *html.Node) (sharedDrawing, bool) {
	drawing := sharedDrawing{place: place}
	for part := range place.Descendants() {
		if part.Type != html.ElementNode {
			continue
		}
		if unsharedDrawingParts[part.Data] || (keptDrawingParts[part.Data] && part.Parent != place) {
			return drawing, false
		}
		for _, attribute := range part.Attr {
			if attribute.Key == "id" || attribute.Key == "class" || strings.HasPrefix(attribute.Key, "data-") {
				return drawing, false
			}
		}
	}
	for child := place.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && keptDrawingParts[child.Data] {
			// The title and description stay, naming the drawing.
			continue
		}
		drawing.parts = append(drawing.parts, child)
	}
	drawing.markup = markupOf(drawing.parts)
	if len(drawing.markup) < smallestSharedDrawing || strings.Contains(drawing.markup, paintServerReference) || generatedname.Contains(drawing.markup) {
		return drawing, false
	}
	// Without its width and height, the svg could take its proportions
	// from its view box, which must then stay in the page.
	if hasAttribute(place, "width") && hasAttribute(place, "height") {
		for _, key := range drawingViewAttributes {
			if value := attributeOf(place, key); value != "" {
				drawing.view = append(drawing.view, html.Attribute{Key: key, Val: value})
				drawing.markup = key + "=" + value + " " + drawing.markup
			}
		}
	}
	return drawing, true
}

// writeSprite shares a sprite of the drawings that no sprite holds yet,
// each drawn once, and records the address of the sprite each is in.
func writeSprite(drawings []sharedDrawing, addresses map[string]string) {
	definitions := svgNode(svgDefinitions)
	var drawn []string
	for _, drawing := range drawings {
		if _, held := addresses[drawing.markup]; held {
			continue
		}
		addresses[drawing.markup] = ""
		drawn = append(drawn, drawing.markup)
		group := svgNode(svgGroup)
		if len(drawing.view) > 0 {
			group = svgNode(svgSymbol)
		}
		group.Attr = append([]html.Attribute{{Key: "id", Val: drawingId(drawing.markup)}}, drawing.view...)
		for _, part := range drawing.parts {
			group.AppendChild(cloneTree(part))
		}
		definitions.AppendChild(group)
	}
	if len(drawn) == 0 {
		return
	}
	sprite := svgNode(atom.Svg.String())
	sprite.Attr = []html.Attribute{{Key: "xmlns", Val: svgNamespace}, {Key: "xmlns:xlink", Val: xlinkNamespace}}
	sprite.AppendChild(definitions)
	address := shareOnce(spriteAsset, markupOf([]*html.Node{sprite}))
	for _, markup := range drawn {
		addresses[markup] = address
	}
}

// refer replaces the parts of the drawing that moved with a reference to
// its drawing in the sprite at address, and removes the attributes that
// moved with them.
func (drawing sharedDrawing) refer(address string) {
	for _, part := range drawing.parts {
		drawing.place.RemoveChild(part)
	}
	for _, attribute := range drawing.view {
		removeAttribute(drawing.place, attribute.Key)
	}
	reference := svgNode(svgReference)
	reference.Attr = []html.Attribute{{Key: "href", Val: address + "#" + drawingId(drawing.markup)}}
	drawing.place.AppendChild(reference)
}

// drawingId is the id of a drawing in a sprite, named by a hash of its
// markup.
func drawingId(markup string) string {
	sum := sha256.Sum256([]byte(markup))
	return drawingIdPrefix + hex.EncodeToString(sum[:])[:12]
}

// insideDrawing reports whether node sits in another drawing.
func insideDrawing(node *html.Node) bool {
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		if isElement(parent, atom.Svg) {
			return true
		}
	}
	return false
}

// markupOf is the markup of nodes, one after another.
func markupOf(nodes []*html.Node) string {
	var buffer bytes.Buffer
	for _, node := range nodes {
		html.Render(&buffer, node)
	}
	return buffer.String()
}

// cloneTree is a copy of node and everything under it, outside any tree.
func cloneTree(node *html.Node) *html.Node {
	copied := &html.Node{Type: node.Type, DataAtom: node.DataAtom, Data: node.Data, Namespace: node.Namespace, Attr: append([]html.Attribute(nil), node.Attr...)}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		copied.AppendChild(cloneTree(child))
	}
	return copied
}

// svgNode is an empty element of a drawing.
func svgNode(name string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: name, DataAtom: atom.Lookup([]byte(name)), Namespace: atom.Svg.String()}
}
