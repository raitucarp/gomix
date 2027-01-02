package guide

func init() {
	Register(DocumentationPage{
		Section:    Guides,
		Order:      5,
		Slug:       "theming",
		Title:      "Theming and presets",
		Summary:    "Themes, the Open Props and high-contrast presets, dark mode and palettes.",
		Content:    theming,
		Parameters: []AppParam{pageTheme(themingGuideTheme()...)},
	})
}

func theming() IsComponent {
	return Content(
		Headline("Theming and presets"),
		Lead("A theme is the set of CSS custom properties every style refers to: colours, fonts, sizes, radii, shadows, easings and keyframes."),

		Subheading("What a theme is"),
		Paragraph("Utilities never write raw values. RoundedLg() writes border-radius: var(--radius-lg), FontSans() writes var(--font-sans), Px(4) writes four times var(--spacing). The theme declares those variables once, on :root, at the top of every page's CSS, so changing the theme restyles everything that uses it."),
		Paragraph("Variables live in namespaces, which give them their prefix: ThemeColor (--color-blue-500), ThemeFont (--font-sans), ThemeText (--text-lg), ThemeSpacing (--spacing), ThemeRadius (--radius-md), ThemeShadow, ThemeBreakpoint, ThemeEase, ThemeAnimate and others. ThemeCustom has no prefix: a custom variable named gray-5 is declared as --gray-5, exactly."),
		Paragraph("gomix ships ThemeDefault: Tailwind's scales for type, spacing, radii and shadows, and the Radix Colors scales for colour."),

		Subheading("Setting the app's theme"),
		Paragraph("An app chooses its theme once, with Theme inside Web; without it, pages use ThemeDefault."),
		CodeListing(themingAppSnippet),

		Subheading("Writing and extending themes"),
		Paragraph("CreateTheme builds a theme from params. ThemeExtend copies a theme and applies params on top, leaving the original untouched, which is how presets are layered. ThemeVariable sets a variable, ThemeDarkVariable sets its value in dark mode, and ThemeConditionalVariable sets a value inside any at-rule, such as a media query or a supports check."),
		CodeListing(themingVariablesSnippet),

		Subheading("The Open Props preset"),
		Paragraph("The openprops package is Open Props as a gomix preset: every Open Props variable, its keyframes and its dark-mode values, under their upstream names (--gray-5, --size-3, --radius-2), so the Open Props documentation applies unchanged. OpenPropsTheme() is the whole preset as a theme; OpenPropsParams() are the same tokens as params, to layer onto another theme; OpenPropsAliases() points gomix's own font weights, easings and animations at the Open Props values."),
		CodeListing(themingLayeredSnippet),
		Paragraph("Each Open Props variable is also a typed token, such as OpenPropsGray5, OpenPropsRadius2 or OpenPropsShadow3. A token renders var(--name), so it goes wherever a style takes a value: Rounded(OpenPropsRadius3), Shadow(OpenPropsShadow2), BgColor(OpenPropsIndigo6). This page has a theme of its own with the Open Props tokens in it, so the examples below are live."),
		Example("Open Props tokens as style values", openPropsCard),
		Example("The Open Props radius scale", openPropsRadii),

		Subheading("The high-contrast preset"),
		Paragraph("The highcontrast package, theme/presets/highcontrast, is the default theme with every colour scale pushed to its ends, so text, borders and solid fills stand out as strongly as they can on the page's surfaces. Its names are prefixed HighContrast. HighContrastTheme is the whole preset as a theme. HighContrastParams are its colours as params, to layer onto another theme built on the Radix colour scales. HighContrastWhenPreferred are the same colours inside @media (prefers-contrast: more), so only readers who ask their system for more contrast get them."),
		CodeListing(themingHighContrastSnippet),
		Paragraph("Forced-colours mode, such as Windows High Contrast, needs no preset. The browser replaces the page's colours with the reader's few system colours and drops every shadow, so every recipe a page uses brings rules for that mode: focus draws an outline in the system's highlight colour, selected, checked, pressed and current parts take the highlight colours, controls keep a visible edge and disabled parts take the system's grey."),

		Subheading("Dark mode"),
		Paragraph("Dark mode follows the reader's operating system through prefers-color-scheme. A theme's dark values are emitted inside @media (prefers-color-scheme: dark), so a variable with a dark value switches by itself, and the Open Props preset carries its own dark values."),
		Paragraph("The semantic tokens are built that way: TokenSurface, TokenInk, TokenEdge, TokenSurfaceCard and the rest name a colour by its role and point at a different step of the gray scale in each mode. A component styled only with semantic and palette tokens supports dark mode with no extra code. When one element must differ in dark mode, wrap its styles in the Dark variant."),
		Example("Semantic tokens switch with the colour scheme", darkModeCard),

		Subheading("Palettes"),
		Paragraph("A palette is a 12-step colour scale of the theme. SetPalette selects one for an element and everything inside it, and the palette tokens (TokenPaletteFill, TokenPaletteSurfaceSoft, TokenPaletteInk, TokenPaletteEdge and so on) then point at that scale, in light and dark mode. The palettes guide shows the built-in ones."),
		Paragraph("Any scale the theme defines is a palette, as long as it has the 12 light steps (jungle-25 to jungle-950) and the 12 dark steps (jungle-dark-25 to jungle-dark-950). This page's theme adds a jungle palette made of Open Props colours:"),
		CodeListing(SourceExcerpt(guideQuotedSources, "theming_theme.go", "jungleScale")),
		Example("A palette from the page's own theme", junglePalette),
		Paragraph("The page gets that theme through a page parameter that replaces the app's theme on this page alone:"),
		CodeListing(SourceExcerpt(guideQuotedSources, "page_theme.go", "pageTheme")),
	)
}

func openPropsCard() IsComponent {
	return Div(
		H3(Text("Weekly report")).Element().Style(TextLg(), FontSemibold()),
		P(Text("Corners, shadow and spacing come from Open Props.")).Element().Style(TextColor(TokenInkSoft)),
	).Element().Style(
		BgColor(TokenSurfaceCard),
		Rounded(OpenPropsRadius3),
		Shadow(OpenPropsShadow3),
		PxBy(OpenPropsSize5), Py(4),
	)
}

func openPropsRadii() IsComponent {
	row := Div().Element().Style(CssFlex(), FlexWrap(), Gap(3))
	for _, radius := range []OpenPropsToken{OpenPropsRadius1, OpenPropsRadius2, OpenPropsRadius3, OpenPropsRadius4, OpenPropsRadius5, OpenPropsRadiusRound} {
		row.Children(Div(Text(radius.Name())).Element().Style(
			BgColor(OpenPropsIndigo6), TextColor(OpenPropsGray0),
			Rounded(radius), Px(4), Py(3), TextXs(), FontMono(),
		))
	}
	return row
}

func darkModeCard() IsComponent {
	return Div(
		P(Text("TokenSurfaceCard and TokenInk: light on light, dark on dark.")).Element().Style(TextColor(TokenInk)),
		P(Text("The border turns to the palette colour in dark mode only.")).Element().Style(TextColor(TokenInkSoft)),
	).Element().Style(
		BgColor(TokenSurfaceCard),
		Border(), BorderColor(TokenEdge),
		Dark(BorderColor(TokenPaletteFill)),
		Px(5), Py(4), RoundedLg(),
	)
}

func junglePalette() IsComponent {
	row := Div(
		Span(Text("Solid")).Element().Style(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), Px(3), Py(1), RoundedMd()),
		Span(Text("Subtle")).Element().Style(BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk), Px(3), Py(1), RoundedMd()),
		Span(Text("Outline")).Element().Style(Border(), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk), Px(3), Py(1), RoundedMd()),
	).Element().Style(CssFlex(), Gap(2))
	SetPalette(row, PaletteJungle)
	return row
}
