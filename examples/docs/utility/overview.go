package utility

func init() {
	Register(DocumentationPage{
		Section: Styles,
		Order:   1,
		Slug:    "",
		Title:   "Styles",
		Summary: "Style any element with typed utilities, variants and theme tokens.",
		Content: overviewPage,
	})
}

func overviewPage() IsComponent {
	return Content(
		Headline("Styles"),
		Lead("A utility is a Go function for one CSS declaration. Style puts utilities on an element, and the page turns each element's utilities into one class with its CSS."),
		Subheading("Applying utilities"),
		Paragraph("Style is a method of every element: call Element on a builder, then Style with any number of utilities. Components that take styles, such as Box, have a Style method of their own; any other component takes them through Element."),
		Example("A card styled with utilities", utilityCard),
		Paragraph("A list of utilities is an ordinary Go slice of ApplyProp, so a style used in several places is a variable, spread into Style. A function that returns a slice makes a style that takes parameters."),
		Example("A shared style in a variable", sharedStyle),
		Subheading("How utilities are named"),
		Paragraph("Utilities follow Tailwind CSS's names, in CamelCase: Tailwind's px-4 is Px(4), rounded-lg is RoundedLg(), text-sm is TextSm(). A few suffixes and prefixes recur across every family:"),
		DataTable(
			[]string{"Form", "Example", "Writes"},
			[]string{"A number on the spacing scale", "Px(4)", "padding-inline: calc(var(--spacing) * 4)"},
			[]string{"A named step of the theme", "RoundedLg(), TextSm(), ShadowMd()", "border-radius: var(--radius-lg)"},
			[]string{"Px for one pixel", "PxPx(), MtPx()", "padding-inline: 1px"},
			[]string{"Neg for a negative value", "NegMt(2)", "margin-top: calc(var(--spacing) * -2)"},
			[]string{"Fraction for a share", "WFraction(0.5)", "width: calc(0.5 * 100%)"},
			[]string{"By for any CSS value", "PxBy(Rem(1.5)), GridColsBy(Literal(\"8rem 1fr\"))", "padding-inline: 1.5rem"},
			[]string{"A colour and a scale step", "BgBlue(100), TextGray(900)", "background-color: var(--color-blue-100)"},
			[]string{"A colour by role", "BgColor(TokenSurfaceTint)", "background-color: var(--gomix-surface-tint)"},
		),
		Paragraph("Values for By utilities come from the value package: Rem, ValuePx and Percent for lengths, Literal for anything written as it is, Hex and Rgb for colours, Calc, Clamp and Mul for expressions."),
		Example("The spacing scale and By", spacingScale),
		Paragraph("In a package that aliases components too, a utility whose name a component or element also has gets the prefix Css: CssFlex and CssGrid (Flex and Grid are layout components), CssP (P is the paragraph element), CssTable, CssContainer, CssStatic, CssContent, CssCol, CssList, CssListItem, and the variants CssGroup and CssData."),
		Subheading("Every property"),
		Paragraph("The utilities are grouped as Tailwind CSS groups them. Each CSS property has a page with every utility that writes it, the CSS each one writes, a preview where it can be seen, and examples of it in use."),
		propertyIndex(),
	)
}
