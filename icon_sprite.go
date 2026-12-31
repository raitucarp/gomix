package gomix

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	// iconSpriteId is the id of the hidden drawing that holds the icons a
	// page repeats.
	iconSpriteId = "gomix-icons"
	// iconIdPrefix starts the id of each icon in the sprite, followed by
	// a hash of its drawing, so an icon has one id on every page.
	iconIdPrefix = "gomix-icon-"
	// smallestSharedDrawing is the size below which a drawing is left
	// where it is: a reference to it would save little.
	smallestSharedDrawing = 96
)

// unsharedDrawingParts are the parts that keep a drawing where it is: an
// id would be repeated, a title or description names only its own
// drawing, and a style or script belongs where it was written.
var unsharedDrawingParts = map[string]bool{"title": true, "desc": true, "style": true, "script": true, "foreignObject": true, "use": true}

// shareRepeatedIcons draws each icon the page shows more than once a
// single time, in a hidden sprite at the end of root, and has every place
// showing it refer to it, keeping its own size, colour and labels. Icons
// shown once are left as they are.
func shareRepeatedIcons(root *html.Node) {
	type drawing struct {
		places []*html.Node
		size   int
	}
	drawings := map[string]*drawing{}
	var order []string
	for node := range root.Descendants() {
		if node.Type != html.ElementNode || node.Data != "svg" || insideDrawing(node) || !shareable(node) {
			continue
		}
		key := nodeAttribute(node, "viewBox") + "\x00" + childMarkup(node)
		found, seen := drawings[key]
		if !seen {
			found = &drawing{size: len(key)}
			drawings[key] = found
			order = append(order, key)
		}
		found.places = append(found.places, node)
	}

	defs := svgNode("defs")
	for _, key := range order {
		found := drawings[key]
		if len(found.places) < 2 || found.size < smallestSharedDrawing {
			continue
		}
		sum := sha256.Sum256([]byte(key))
		id := iconIdPrefix + hex.EncodeToString(sum[:])[:12]
		icon := svgNode("g")
		icon.Attr = []html.Attribute{{Key: "id", Val: id}}
		for _, place := range found.places {
			for child := place.FirstChild; child != nil; child = place.FirstChild {
				place.RemoveChild(child)
				if place == found.places[0] {
					icon.AppendChild(child)
				}
			}
			reference := svgNode("use")
			reference.Attr = []html.Attribute{{Key: "href", Val: "#" + id}}
			place.AppendChild(reference)
		}
		defs.AppendChild(icon)
	}
	if defs.FirstChild == nil {
		return
	}
	sprite := svgNode("svg")
	sprite.Namespace = ""
	sprite.Attr = []html.Attribute{{Key: "id", Val: iconSpriteId}, {Key: "hidden"}, {Key: "aria-hidden", Val: "true"}}
	sprite.AppendChild(defs)
	root.AppendChild(sprite)
}

// shareable reports whether a drawing may be drawn elsewhere: it has
// parts, and none of them is one that must stay where it is.
func shareable(drawing *html.Node) bool {
	if drawing.FirstChild == nil {
		return false
	}
	for part := range drawing.Descendants() {
		if part.Type != html.ElementNode {
			continue
		}
		if unsharedDrawingParts[part.Data] || nodeAttribute(part, "id") != "" {
			return false
		}
	}
	return true
}

// insideDrawing reports whether node sits in another drawing.
func insideDrawing(node *html.Node) bool {
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		if parent.Type == html.ElementNode && parent.Data == "svg" {
			return true
		}
	}
	return false
}

// childMarkup is the markup of node's children.
func childMarkup(node *html.Node) string {
	var buffer bytes.Buffer
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		html.Render(&buffer, child)
	}
	return buffer.String()
}

// svgNode is an empty element of a drawing.
func svgNode(name string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: name, DataAtom: atom.Lookup([]byte(name)), Namespace: "svg"}
}

// nodeAttribute is the value of node's attribute named key.
func nodeAttribute(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}
