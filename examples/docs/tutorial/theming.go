package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   12,
		Slug:    "theming",
		Title:   "Theme an app",
		Summary: "Extend the theme with Open Props, add a palette, style buttons with a recipe, and support dark mode.",
		Content: themingTutorial,
	})
}

func themingTutorial() IsComponent {
	return Content(
		Headline("Theme an app"),
		Lead("Tide is a one-page app that shows its theme at work: the Open Props preset for radii and shadows, a brand palette of its own, buttons styled by a recipe, and colours that follow light and dark mode."),
		Paragraph("The finished code is the module examples/tutorials/theming. Its doc.go includes the theme package, whose names are prefixed Theme (ThemeExtend, ThemeVariable), and the Open Props preset, prefixed OpenProps."),
		CodeListing(SourceFile(ThemingSource, "doc.go")),

		Subheading("1. Extend the default theme"),
		Paragraph("ThemeExtend copies a theme and applies parameters on top, so the app keeps all of gomix's defaults and changes only what it names. OpenPropsParams adds the Open Props variables, OpenPropsAliases makes gomix's font weights, easings and animations use them, and brandPalette adds the app's own colours. Theme, a web parameter, sets the theme for every page."),
		CodeListing(SourceExcerpt(ThemingSource, "theme.go", "appTheme")),

		Subheading("2. A palette of your own"),
		Paragraph("A palette is a 12-step colour scale. The brand palette is made of Open Props' indigo: twelve steps for light mode, and twelve for dark mode where the backgrounds are the darkest indigos and the text the lightest."),
		CodeListing(SourceExcerpt(ThemingSource, "brand_palette.go", "brandLight")),
		Paragraph("The steps become theme colours named brand-25 to brand-950, with brand-dark- in front for dark mode. Naming the palette is all it takes for SetPalette to accept it: every palette token, from TokenPaletteFill to TokenPaletteInk, then resolves to a step of the brand scale."),
		CodeListing(SourceExcerpt(ThemingSource, "brand_palette.go", "brandPalette")),
		CodeListing(SourceExcerpt(ThemingSource, "brand_palette.go", "PaletteBrand")),

		Subheading("3. A recipe for your buttons"),
		Paragraph("A recipe names a component's look once: a base style, variants, and the default variant. Its colours are palette tokens, so the same recipe works in every palette; its radius and shadow are Open Props tokens, which are style values like any other."),
		CodeListing(SourceExcerpt(ThemingSource, "button.go", "buttonRecipe")),
		Paragraph("Part gives an element the recipe's class and Set chooses a variant, written as a data attribute, so the CSS for each variant is written once however many buttons there are."),
		CodeListing(SourceExcerpt(ThemingSource, "button.go", "ActionButton")),

		Subheading("4. Every palette, one recipe"),
		Paragraph("The page shows the three buttons in four palettes. SetPalette on each row is the only difference between them."),
		CodeListing(SourceExcerpt(ThemingSource, "palettes.go", "PaletteRows")),

		Subheading("5. Dark mode"),
		Paragraph("Nothing in the page mentions dark mode. Every colour is a semantic token, such as TokenSurfaceCard or TokenInkSoft, or a palette token, and each token has a light and a dark value; the browser picks one by the reader's colour scheme. The brand palette's dark steps take part in the same way."),
		CodeListing(SourceExcerpt(ThemingSource, "style.go", "pageStyle")),
		CodeListing(SourceExcerpt(ThemingSource, "home.go", "home")),
		Paragraph("When one element needs a different look in dark mode only, wrap its utilities in Dark; the tokens cover everything else."),

		Subheading("6. Run it"),
		CodeListing(SourceExcerpt(ThemingSource, "routes.go", "Routes")),
		CodeListing(SourceFile(ThemingSource, "cmd/theming/main.go")),
		CodeListing(themingRunCommands),
		Paragraph("Switch your system between light and dark while the page is open: every colour changes, the brand palette included."),
	)
}
