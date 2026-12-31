package designsystem

func textStylesPage() IsComponent {
	return Content(
		Headline("Text styles and settings"),
		Lead("DesignTextStyle names a text style, as a design tool's text styles do: its size and, as you choose, its weight, line height, letter spacing and fonts. DesignTypography styles an element with one."),
		Example("Harbour's display and eyebrow styles", textStyles),
		Paragraph("A text style becomes theme variables: display sets --text-display, --text-display--font-weight, --text-display--line-height and so on. DesignTypography reads those, so a mode or another design system can change a style without touching the elements that use it. What a style leaves out, the element inherits."),
		DataTable(
			[]string{"Setting", "Sets"},
			[]string{"DesignWeight(700)", "font-weight, from 1 to 1000"},
			[]string{"DesignLineHeight(1.1)", "line-height, as a multiple of the size"},
			[]string{"DesignLetterSpacing(ValueEm(-0.02))", "letter-spacing"},
			[]string{"DesignFontFamily(\"Georgia\", \"serif\")", "font-family, quoting names with spaces"},
		),

		Subheading("Every other setting"),
		Paragraph("DesignSettings takes any of the theme's params, so everything the theme holds is part of the design system: fonts, the spacing unit, radii, shadows, blur, breakpoints, containers, easing curves and animations. DesignBase starts from another theme, such as the Open Props preset, instead of gomix's default."),
		CodeFile("harbour.go", settingsSnippet),
		Paragraph("Harbour sets rounder corners this way: RoundedMd and RoundedXl, and every component that uses them, are rounder inside it."),
		Example("Corners from Harbour's radii", textRadii),
		RelatedLinks(
			RelatedLink{Title: "Theme variables", Path: "/styles/theme"},
			RelatedLink{Title: "Font size utilities", Path: "/styles/font-size"},
		),
	)
}
