package designsystem

func designTokensPage() IsComponent {
	return Content(
		Headline("Design tokens"),
		Lead("A design system reads and writes the W3C Design Tokens format, the JSON that Penpot, Tokens Studio for Figma and other design tools share. Designers keep tokens in their tool; Go reads the same file, and writes it back."),

		Subheading("Writing tokens"),
		Paragraph("Tokens writes a design system as a token file, to save as harbour.tokens.json: its colour scales and every setting that differs from gomix's default theme, its text styles as typography tokens, and its roles, which refer to the scale steps they use. Resolver writes a resolver document, harbour.resolver.json, that also holds dark mode, as the dark context of a colorScheme modifier, and each mode as a modifier of its own."),
		CodeFile("export.go", exportSnippet),
		Example("Beacon's token file, written by Tokens", beaconExport),
		Paragraph("Values the format has no type for, such as an animation or a length in em, keep their CSS in gomix's extension of the file, so reading the file back gives the same design system."),

		Subheading("Reading tokens"),
		Paragraph("DesignTokens and DesignTokensFile read a token file or a resolver document into a design system. Params after them add to what the file sets, or change it."),
		CodeFile("harbour.go", importSnippet),
		Paragraph("Tokens in gomix's groups go where those groups say: color to colours, font to fonts, text to text styles, radius to radii, role to roles. Tokens from anywhere else go by their type, named after their whole path: a colour at Lantern.Glow becomes the colour lantern-glow, and a border radius at Lantern.Corner the radius lantern-corner. References between tokens become references between CSS variables, so changing one token changes everything that refers to it."),
		CodeFile("lantern.tokens.json", string(lanternTokens)),
		Example("A design system read from a token file", lanternImport),

		Subheading("Sets, themes and modifiers"),
		Paragraph("A resolver document lays sets of tokens over each other and picks a context of each modifier. Its sets, and each modifier's default context, make the design system; a modifier whose contexts are light and dark gives dark mode, and every other context becomes a mode named after it, or after its modifier for a context named on. Penpot's themes and Tokens Studio's theme groups map onto modifiers the same way."),
		CodeFile("harbour.go", resolverFileSnippet),
		DataTable(
			[]string{"Format", "Reads", "Writes"},
			[]string{"Token types", "color, dimension, number, fontFamily, fontWeight, duration, cubicBezier, shadow, typography, border, transition, gradient, strokeStyle", "color, dimension, number, fontFamily, fontWeight, cubicBezier, shadow, typography"},
			[]string{"References", "{group.token}, $ref JSON pointers, $root, $extends", "{group.token}"},
			[]string{"Tool types", "Penpot's spacing, sizing, borderRadius, borderWidth, opacity and the like", "—"},
			[]string{"Resolver", "sets, modifiers and resolutionOrder, inline or in files", "one file with everything inline"},
		),
		ExternalLink("Design Tokens Format Module 2025.10", "https://www.designtokens.org/tr/2025.10/format/"),
		ExternalLink("Design Tokens Resolver Module 2025.10", "https://www.designtokens.org/tr/2025.10/resolver/"),
	)
}
