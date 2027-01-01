package progress_circle

import "github.com/raitucarp/gomix/element"

// The ring is drawn in a 100 by 100 box. The range circle's path length
// is 100 too, so its dash is the percentage done.
const (
	ringCenter = "50"
	ringRadius = "45"
)

// ring draws the circle's track and the range over it.
func ring() (svg *element.HtmlElement, rangeCircle *element.HtmlElement) {
	svg = element.Svg().ViewBox(0, 0, 100, 100).Element()
	recipe.Part(svg, partSvg)
	svg.Aria("hidden", "true")

	track := circle()
	recipe.Part(track, partTrack)
	rangeCircle = circle()
	recipe.Part(rangeCircle, partRange)
	rangeCircle.AddAttribute("pathLength", "100")
	rangeCircle.AddAttribute("transform", "rotate(-90 50 50)")

	svg.Children(track, rangeCircle)
	return svg, rangeCircle
}

// circle is an SVG circle element filling the ring's box.
func circle() *element.HtmlElement {
	element := element.Svg().Element()
	element.ChangeTagName("circle")
	element.AddAttribute("cx", ringCenter)
	element.AddAttribute("cy", ringCenter)
	element.AddAttribute("r", ringRadius)
	element.AddAttribute("fill", "none")
	return element
}
