package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   9,
		Slug:    "vector-graphics",
		Title:   "SVG",
		Summary: "Vector drawings from embedded .svg files.",
		Content: svgPage,
	})
}

func svgPage() IsComponent {
	return Content(
		Headline("SVG"),
		Lead("SVG drawings scale to any size without losing sharpness."),
		Paragraph("SvgString turns SVG markup into an element. Keep the markup in an .svg file and embed it, as this guide does, rather than writing it in a Go string. The icons modules do the same for thousands of icons; prefer them for icons."),
		Example("An embedded SVG file", embeddedSvg),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
