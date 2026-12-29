package page

func init() {
	Register(DocumentationPage{
		Section: GettingStarted,
		Order:   9,
		Slug:    "credits",
		Title:   "Credits",
		Summary: "The open-source work gomix builds on.",
		Content: credits,
	})
}

func credits() IsComponent {
	return Content(
		Headline("Credits"),
		Lead("gomix builds on the work of others."),

		Subheading("Radix Colors"),
		Paragraph("The default colour scales are Radix Colors 3.0.0 by WorkOS (formerly Modulz): 31 scales of 12 steps, in light and dark, solid and alpha forms. They are copied unchanged and used under the MIT License; the license text is in theme/NOTICE."),
		ExternalLink("radix-ui.com/colors", "https://www.radix-ui.com/colors"),

		Subheading("Open Props"),
		Paragraph("The Open Props preset is generated from Open Props by Adam Argyle, used under the MIT License; the license text is in theme/presets/openprops/LICENSE."),
		ExternalLink("open-props.style", "https://open-props.style"),

		Subheading("Component design"),
		Paragraph("The component catalogue follows the concepts of Chakra UI and the Open UI community group. The components are written for gomix and contain no code from either."),
	)
}
