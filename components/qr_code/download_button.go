package qr_code

import (
	"encoding/base64"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// DownloadButtonComponent is a link that downloads a QR code as an SVG
// file.
type DownloadButtonComponent struct {
	element *element.HtmlElement
}

// DownloadButton renders a link that downloads code as an SVG file named
// fileName, showing children. The file holds black modules on white,
// with the code's error correction and quiet zone, whatever its colours
// on the page.
func DownloadButton(code *RootComponent, fileName string, children ...components.IsComponent) *DownloadButtonComponent {
	element := element.A().Element()
	recipe.Part(element, partDownloadButton)
	element.AddAttribute("download", fileName)
	for _, child := range children {
		element.Children(child.Element())
	}
	if grid := code.encode(); grid != nil {
		file := standaloneImage(grid, code.margin).Render()
		element.AddAttribute("href", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString([]byte(file)))
	} else {
		element.AddAttribute("aria-disabled", "true")
	}
	return &DownloadButtonComponent{element: element}
}

// Element returns the download button's element.
func (button *DownloadButtonComponent) Element() *element.HtmlElement { return button.element }

// standaloneImage returns an SVG document of grid: black modules on a
// white ground, with a quiet zone of margin modules.
func standaloneImage(grid *matrix, margin int) *element.HtmlElement {
	side := strconv.Itoa(grid.size + 2*margin)
	image := element.Svg().Element()
	image.AddAttribute("xmlns", "http://www.w3.org/2000/svg")
	image.AddAttribute("viewBox", "0 0 "+side+" "+side)
	image.AddAttribute("width", side+"0")
	image.AddAttribute("height", side+"0")
	image.AddAttribute("shape-rendering", "crispEdges")

	ground := element.Span().Element()
	ground.ChangeTagName("rect")
	ground.AddAttribute("width", "100%")
	ground.AddAttribute("height", "100%")
	ground.AddAttribute("fill", "#fff")
	image.Children(ground, modulePath(grid, margin))
	return image
}
