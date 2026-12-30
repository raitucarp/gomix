package designsystem

func colourScalesPage() IsComponent {
	return Content(
		Headline("Colour scales"),
		Lead("DesignColorScale works a whole colour scale out from one colour: twelve steps for light mode and twelve for dark mode, each also translucent, in the shape of gomix's own scales. The colour you give is step 700, the solid fill, in both modes."),
		Paragraph("The steps follow the scales of Radix Colors, worked in OKLCH so that each step has the same perceived lightness whatever the hue: 25 and 50 for backgrounds, 100 to 300 for component backgrounds, 400 to 600 for borders, 700 and 800 for solid fills, 900 and 950 for text. A colour too vivid for a screen loses chroma until it fits, keeping its hue and lightness."),
		Example("Harbour's tide and sand scales, light and dark", scaleSwatches),

		Subheading("A scale is a palette"),
		Paragraph("A scale works wherever the theme's own scales do. Every component takes it as a palette, so a button picks its fill, its hover and its text from it, and text on a light fill turns dark by itself: sand's solid step is light, so its buttons get dark text."),
		Example("Buttons and badges in the tide and sand palettes", scalePalettes),
		Paragraph("Utilities take a step as a value with DesignScaleColor: DesignScaleColor(\"tide\", 100) is step 100 of light mode. Name the dark steps tide-dark and the translucent ones tide-alpha."),
		Example("Steps as utility values", scaleUtilities),

		Subheading("Steps by hand"),
		Paragraph("Any step can be set by hand, in light mode with DesignLightStep and in dark mode with DesignDarkStep. The steps you leave are still worked out."),
		CodeFile("harbour.go", scaleStepsSnippet),
		RelatedLinks(
			RelatedLink{Title: "Roles: where the steps are used", Path: "/styles/roles-and-modes"},
			RelatedLink{Title: "Background colour utilities", Path: "/styles/background-color"},
		),
	)
}
