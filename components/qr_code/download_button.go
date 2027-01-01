package qr_code

import (
	"encoding/base64"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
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
	tag := element.A().Element()
	recipe.Part(tag, partDownloadButton)
	tag.AddAttribute("download", fileName)
	for _, child := range children {
		tag.Children(child.Element())
	}
	if grid := code.encode(); grid != nil {
		file := standaloneImage(grid, code.margin).Render()
		tag.AddAttribute("href", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString([]byte(file)))
	} else {
		tag.AriaDisabled(true)
	}
	return &DownloadButtonComponent{element: tag}
}

// Element returns the download button's element.
func (button *DownloadButtonComponent) Element() *element.HtmlElement { return button.element }

// standaloneImage returns an SVG document of grid: black modules on a
// white ground, with a quiet zone of margin modules.
func standaloneImage(grid *matrix, margin int) *element.HtmlElement {
	side := grid.size + 2*margin
	image := element.Svg().Standalone().ViewBox(0, 0, side, side).Width(side * 10).Height(side * 10).ShapeRenderingCrispEdges().Element()

	ground := element.Span().Element()
	ground.ChangeTagName("rect")
	ground.AddAttribute("width", "100%")
	ground.AddAttribute("height", "100%")
	ground.AddAttribute("fill", "#fff")
	image.Children(ground, modulePath(grid, margin))
	return image
}
