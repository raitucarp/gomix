package icons

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// drawInCurrentColor makes an icon take the colour of the text around it,
// as the sets that write currentColor themselves do. Many sets instead
// leave the fill unsaid, which fills black, or paint their shapes black or
// nearly black: either way a dark page all but hides them. So an svg that
// says nothing of its fill gets the fill currentColor, and every black or
// nearly black fill and stroke inside it, as an attribute, in a style or
// in a stylesheet of the svg, becomes currentColor. Real colours, such as
// those of the multicoloured sets, are kept, and so is a fill turned off
// to draw with strokes.
func drawInCurrentColor(icon *element.HtmlElement) {
	root := icon.GetNode()
	if !hasAttribute(root, "fill") {
		icon.AddAttribute("fill", "currentColor")
	}
	for node := range root.Descendants() {
		if node.Type == html.TextNode && node.Parent != nil && node.Parent.Data == "style" {
			node.Data = recolourStylesheet(node.Data)
			continue
		}
		if node.Type != html.ElementNode {
			continue
		}
		for index, attribute := range node.Attr {
			switch attribute.Key {
			case "fill", "stroke":
				if isNearlyBlack(attribute.Val) {
					node.Attr[index].Val = "currentColor"
				}
			case "style":
				node.Attr[index].Val = recolourStyle(attribute.Val)
			}
		}
	}
}

// recolourStyle turns the black or nearly black fill and stroke of an
// inline style into currentColor.
func recolourStyle(style string) string {
	declarations := strings.Split(style, ";")
	for index, declaration := range declarations {
		property, value, found := strings.Cut(declaration, ":")
		if !found {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(property))
		if (name == "fill" || name == "stroke") && isNearlyBlack(value) {
			declarations[index] = property + ": currentColor"
		}
	}
	return strings.Join(declarations, ";")
}

// colourDeclaration matches a fill or stroke declaration of a stylesheet
// and its value.
var colourDeclaration = regexp.MustCompile(`(?i)\b(fill|stroke)(\s*:\s*)([^;}]+)`)

// recolourStylesheet turns the black or nearly black fills and strokes of
// a stylesheet inside an svg, as Eva Icons writes them, into currentColor.
func recolourStylesheet(stylesheet string) string {
	return colourDeclaration.ReplaceAllStringFunc(stylesheet, func(declaration string) string {
		parts := colourDeclaration.FindStringSubmatch(declaration)
		if !isNearlyBlack(parts[3]) {
			return declaration
		}
		return parts[1] + parts[2] + "currentColor"
	})
}

// isNearlyBlack reports whether a colour is black or so close to it that
// it is meant as the ink of the icon: black, or a hex colour none of whose
// channels is above darkestChannel.
func isNearlyBlack(colour string) bool {
	colour = strings.ToLower(strings.TrimSpace(colour))
	if colour == "black" {
		return true
	}
	hex, isHex := strings.CutPrefix(colour, "#")
	if !isHex {
		return false
	}
	switch len(hex) {
	case 3, 4:
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	case 6, 8:
		hex = hex[:6]
	default:
		return false
	}
	for channel := 0; channel < 6; channel += 2 {
		level, err := strconv.ParseUint(hex[channel:channel+2], 16, 8)
		if err != nil || level > darkestChannel {
			return false
		}
	}
	return true
}

// darkestChannel is the most any channel of a colour may hold for the
// colour to count as nearly black: Circum's #1e1e23 does.
const darkestChannel = 0x30

func hasAttribute(node *html.Node, key string) bool {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return true
		}
	}
	return false
}
