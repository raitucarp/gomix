package motion

import (
	_ "embed"
	"strings"

	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// stylesheet paints every effect.
//
//go:embed motion.css
var stylesheet string

// motionStyles returns the motion stylesheet for a page that uses an
// effect, or "".
func motionStyles(_ *theme.Theme, root *html.Node) string {
	if usesMotion(root) {
		return stylesheet
	}
	return ""
}

// usesMotion reports whether an element under root, or root, has a motion
// attribute.
func usesMotion(root *html.Node) bool {
	if hasMotionAttribute(root) {
		return true
	}
	for node := range root.Descendants() {
		if hasMotionAttribute(node) {
			return true
		}
	}
	return false
}

func hasMotionAttribute(node *html.Node) bool {
	if node.Type != html.ElementNode {
		return false
	}
	for _, attribute := range node.Attr {
		if strings.HasPrefix(attribute.Key, attributePrefix) {
			return true
		}
	}
	return false
}
