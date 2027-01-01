package markup

// The examples of the SVG elements, one per element page.

func svgElement() IsComponent {
	return Svg().ViewBox(0, 0, 24, 24).Width(48).Height(48).PreserveAspectRatioXMidYMid().AspectRatioFitMeet().
		Element().AriaLabel("An empty drawing").Style(Border(), BorderColor(TokenEdge))
}

func svgStringElement() IsComponent { return embeddedSvg() }
