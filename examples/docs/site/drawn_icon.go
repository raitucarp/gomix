package site

import (
	"embed"
	"strings"
)

// drawnIcons are icons drawn for this site where no Lucide icon shows a
// page's subject, such as padding or a ring: 24 units square, two-unit
// round strokes in currentColor, as Lucide draws.
//
//go:embed drawn_icons/*.svg
var drawnIcons embed.FS

// drawnIcon is the drawn icon of name, the name of its file without .svg.
func drawnIcon(name string) func() IsComponent {
	return func() IsComponent {
		source, err := drawnIcons.ReadFile("drawn_icons/" + name + ".svg")
		if err != nil {
			panic("no drawn icon " + name)
		}
		svg, err := SvgString(strings.TrimSpace(string(source)))
		if err != nil {
			panic("drawn icon " + name + ": " + err.Error())
		}
		return svg.Element()
	}
}
