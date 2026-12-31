package designsystem

func overviewPage() IsComponent {
	return Content(
		Headline("Design system"),
		Lead("The design package describes a whole design system in Go, as Figma's variables and styles or Penpot's tokens do: colour scales, type, spacing, radii and shadows, the colour each role plays in light and dark mode, modes such as compact or high contrast, and the look of each component. One DesignSystem holds it all."),
		Subheading("Install"),
		CodeFile("main.go", installSnippet),
		Paragraph("Every page below styles its examples with Harbour, a design system of deep tide blue and warm sand, a serif display face and rounder corners. This is all of it:"),
		CodeFile("harbour.go", harbourSource),

		Subheading("The same components, another design system"),
		Paragraph("Nothing in the components changes: they read the theme's variables and the roles' tokens, and the design system sets those. On the left, gomix's own look; on the right, the same markup inside Harbour."),
		Example("A card in gomix's look and in Harbour's", sideBySide),

		Subheading("Across an app, or inside one element"),
		Paragraph("UseDesignSystem styles every page of an app with a design system, or one page when PageAt is given it: its theme becomes the page's theme, its roles, palette and modes go on the root, and its component looks replace the registered ones."),
		CodeFile("main.go", useDesignSystemSnippet),
		Paragraph("Apply styles one element and what it holds, which is how these pages show Harbour beside gomix's own look. The page gets only the CSS that differs from its theme, inside that element."),
		CodeFile("card.go", applySnippet),

		Subheading("What a design system holds"),
		DataTable(
			[]string{"Param", "What it sets"},
			[]string{"DesignColorScale(name, colour)", "A colour scale of twelve light and twelve dark steps, solid and translucent."},
			[]string{"DesignTextStyle(name, size, settings...)", "A named text style: weight, line height, letter spacing, fonts."},
			[]string{"DesignSettings(theme params...)", "Any theme setting: fonts, spacing, radii, shadows, breakpoints, easing."},
			[]string{"DesignBase(theme)", "The theme the design system starts from, such as Open Props."},
			[]string{"DesignRole(token, value)", "The colour a role plays, in light and dark mode."},
			[]string{"DesignDefaultPalette(palette)", "The palette components use where none is picked."},
			[]string{"DesignMode(name, params...)", "Settings and roles that apply inside an element that turns the mode on."},
			[]string{"DesignComponent(name, options...)", "New variants and changed styles for a component's recipe."},
			[]string{"DesignTokens(data), DesignTokensFile(files, name)", "What a W3C design-token file sets, from Penpot, Figma or gomix."},
			[]string{"DesignParams(params...)", "Several params as one, to share pieces between design systems."},
		),
		RelatedLinks(
			RelatedLink{Title: "Colour scales from one colour", Path: "/styles/colour-scales"},
			RelatedLink{Title: "Roles and modes", Path: "/styles/roles-and-modes"},
			RelatedLink{Title: "Design tokens for Penpot and Figma", Path: "/styles/design-tokens"},
			RelatedLink{Title: "Reference: every function of the design package", Path: "/reference/design"},
		),
	)
}
