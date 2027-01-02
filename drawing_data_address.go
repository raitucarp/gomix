package gomix

import (
	"strings"

	"golang.org/x/net/html"
)

// drawingDataPrefix starts the data address of a drawing.
const drawingDataPrefix = "data:" + "image/svg+xml,"

// drawingFrameAttributes are the attributes of a drawing's svg element that
// say how it is drawn, which its data address keeps: its coordinate system
// and its paint. Its size, classes, labels and data attributes belong to
// the page.
var drawingFrameAttributes = map[string]bool{
	"viewBox": true, "preserveAspectRatio": true, "opacity": true,
}

// drawingAddress is a data address holding the drawing as an SVG document
// of its own, and whether the drawing can be held in one: one with a
// script, a link, an image, a reference to another drawing or to a part
// of the page, or a foreign object cannot.
func drawingAddress(drawing *html.Node) (string, bool) {
	for part := range drawing.Descendants() {
		if part.Type == html.ElementNode && unsharedDrawingParts[part.Data] {
			return "", false
		}
		if part.Type == html.ElementNode {
			for _, attribute := range part.Attr {
				if attribute.Namespace != "" || strings.Contains(attribute.Val, paintServerReference) {
					return "", false
				}
			}
		}
	}
	document := svgNode(drawing.Data)
	document.Attr = []html.Attribute{{Key: "xmlns", Val: svgNamespace}}
	for _, attribute := range drawing.Attr {
		if attribute.Namespace == "" && (drawingFrameAttributes[attribute.Key] || (paintAttributes[attribute.Key] && attribute.Key != "width" && attribute.Key != "height")) {
			document.Attr = append(document.Attr, attribute)
		}
	}
	for child := drawing.FirstChild; child != nil; child = child.NextSibling {
		document.AppendChild(cloneTree(child))
	}
	markup := markupOf([]*html.Node{document})
	minified, err := assetMinifier.String(spriteAsset.mediaType, markup)
	if err != nil {
		minified = markup
	}
	return drawingDataPrefix + escapeDrawingData(minified), true
}

// escapeDrawingData writes an SVG document so it can stand in a quoted
// address of a stylesheet: the characters an address or a stylesheet
// string treats specially are percent-encoded, and the document's double
// quotes become single ones when it has none of those, which is shorter.
func escapeDrawingData(document string) string {
	quote := "%22"
	if !strings.Contains(document, "'") {
		quote = "'"
	}
	return strings.NewReplacer(
		"%", "%25", "#", "%23", "<", "%3C", ">", "%3E", `"`, quote, `\`, "%5C", "\n", "%0A", "\r", "%0D",
	).Replace(document)
}
