package gomix

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/components"
	"golang.org/x/net/html"
)

// paintClassPrefix starts the class of a drawing's paint, followed by a
// hash of it, so a paint has one class on every page.
const paintClassPrefix = "gomix-paint-"

// paintAttributes are the presentation attributes of a drawing's svg
// element that CSS can say as well: how its parts are filled and stroked,
// and its size.
var paintAttributes = map[string]bool{
	"fill": true, "fill-opacity": true, "fill-rule": true, "clip-rule": true,
	"stroke": true, "stroke-width": true, "stroke-linecap": true, "stroke-linejoin": true,
	"stroke-miterlimit": true, "stroke-dasharray": true, "stroke-dashoffset": true, "stroke-opacity": true,
	"paint-order": true, "shape-rendering": true, "width": true, "height": true,
}

// plainNumber is a length with no unit, which CSS reads as pixels only
// when it says so.
var plainNumber = regexp.MustCompile(`^[0-9.]+$`)

// paintDrawings moves the paint of each drawing in root, the presentation
// attributes of its svg element, such as an icon's stroke, into a rule
// for one class, which the drawing takes instead. A page that shows many
// icons drawn alike then says how once, not on every one. It returns the
// stylesheet of those rules, in the paint layer under every other, where
// they yield to any style as the attributes did; or "" when no drawing
// has paint to move.
func paintDrawings(root *html.Node) string {
	rules := map[string]string{}
	for node := range root.Descendants() {
		if node.Type != html.ElementNode || node.Data != "svg" || insideDrawing(node) {
			continue
		}
		var declarations []string
		kept := make([]html.Attribute, 0, len(node.Attr))
		for _, attribute := range node.Attr {
			if paintAttributes[attribute.Key] && attribute.Namespace == "" {
				declarations = append(declarations, attribute.Key+":"+cssLength(attribute.Key, attribute.Val))
				continue
			}
			kept = append(kept, attribute)
		}
		// Moving a single attribute saves too little to be worth a class.
		if len(declarations) < 2 {
			continue
		}
		node.Attr = kept
		rule := strings.Join(declarations, ";")
		sum := sha256.Sum256([]byte(rule))
		class := paintClassPrefix + hex.EncodeToString(sum[:])[:8]
		addClass(node, class)
		rules[class] = rule
	}
	if len(rules) == 0 {
		return ""
	}
	classes := make([]string, 0, len(rules))
	for class := range rules {
		classes = append(classes, class)
	}
	slices.Sort(classes)
	var stylesheet strings.Builder
	stylesheet.WriteString("@layer " + components.LayerPaint + "{")
	for _, class := range classes {
		stylesheet.WriteString(":where(." + class + "){" + rules[class] + "}")
	}
	stylesheet.WriteString("}")
	return stylesheet.String()
}

// cssLength is an attribute's value as CSS says it: a size with no unit is
// in pixels.
func cssLength(key, value string) string {
	if (key == "width" || key == "height") && plainNumber.MatchString(value) {
		return value + "px"
	}
	return value
}

// addClass adds class to node's classes.
func addClass(node *html.Node, class string) {
	for index, attribute := range node.Attr {
		if attribute.Key == "class" {
			node.Attr[index].Val = strings.TrimSpace(attribute.Val + " " + class)
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: "class", Val: class})
}
