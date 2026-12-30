package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   2,
		Slug:    "styling",
		Title:   "Utility classes",
		Summary: "Style any element with typed utilities, variants and theme tokens.",
		Content: styling,
	})
}

func styling() IsComponent {
	return Content(
		Headline("Utility classes"),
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

		Subheading("Variants"),
		Paragraph("A variant wraps utilities that apply only in some state: Hover(BgColor(TokenSurfaceTint)) changes the background while the pointer is over the element. Variants take any number of utilities and nest, so Md(Hover(...)) applies on hover on wide screens only, and Dark(Hover(...)) on hover in dark mode."),
		Example("Hover, focus, active and disabled", stateVariants),
		Paragraph("Breakpoints apply from a width up: Sm from 40rem, Md from 48rem, Lg from 64rem, Xl from 80rem and TwoXl from 96rem. Design for narrow screens first, then add what changes as the screen widens. MaxSm, MaxMd and the other Max variants apply below a width instead; Min and Max with a SelectorParam take a width of your own."),
		Example("A row that becomes three columns from Md", responsiveRow),
		Paragraph("Dark applies when the reader's system prefers a dark colour scheme. The theme's tokens switch by themselves, so a style written in tokens needs no Dark; Dark is for colours chosen directly, such as a step of a colour scale."),
		Example("Dark mode for a colour scale", darkModeVariant),
		Paragraph("Some variants take an argument, given with SelectorParam: Has, Not, Is and In take a selector, Nth a formula, Aria and CssData an attribute, Supports a condition. CssGroup styles an element by the state of an ancestor with the class group, and Peer by the state of an earlier sibling with the class peer."),
		Example("Styling children by their parent's state", groupVariant),
		Note("Known gap: call Class before Style, as the example does. A class added after Style takes the place of the utility class when the page renders, and the element loses its utilities."),
		Example("Structure and attributes", structuralVariants),
		Paragraph("Pseudo-element variants style a part of an element that is not in the markup: Before and After with Content, Placeholder, Selection, Marker for list bullets, File for a file input's button and Backdrop for a dialog's backdrop."),
		Example("Placeholder and selection", pseudoElementVariants),
		variantFamilies(),

		Subheading("Theme tokens"),
		Paragraph("Utilities read the theme through CSS variables, so changing the theme restyles every utility that uses it. The spacing scale is one variable, --spacing; radii, type sizes, shadows and breakpoints are named steps. Colours come two ways: a colour scale and a step, such as BgBlue(500), or a token that names a colour by its role. The scales are Radix Colors, each with twelve steps named 25, 50 and 100 to 950, and alpha and dark versions of each."),
		Paragraph("Semantic tokens (TokenSurface, TokenInk, TokenEdge, TokenInkSoft, TokenSurfaceCard and more) have a light and a dark value each, so they follow the colour scheme. Palette tokens (TokenPaletteFill, TokenPaletteOnFill, TokenPaletteSurfaceSoft, TokenPaletteInk) take their colours from the palette that SetPalette chose for the element or an ancestor. Every token also has a long name, such as TokenSurfaceTint for TokenSurfaceTint."),
		Example("Steps of the theme", themeSteps),
		Example("One style in three palettes", paletteTokens),
		relatedLinks(
			relatedLink{"Colour palettes and tokens", "/guides/palettes"},
			relatedLink{"Theming: change the variables behind the utilities", "/guides/theming"},
		),

		Subheading("From utilities to CSS"),
		Paragraph("Style does not write CSS. It records the element's declarations in data-style attributes, one per variant, and names a class after them: css- and eight hexadecimal digits of a hash of those declarations. Elements styled alike get the same name, whatever their content, so a page has one rule for each distinct style however often it appears."),
		Example("Elements styled alike share one class", sharedClassNames),
		Paragraph("When the page renders, it collects the classes of the elements it contains, writes one rule for each, and removes the data-style attributes. Rules for variants come after the plain rules, in a fixed order: states and other selectors, then preferences such as dark mode, then breakpoints from narrow to wide, so the widest breakpoint that applies wins. Rules for one variant share one media query. The CSS goes into the page's head, so a page carries exactly the CSS it uses and needs no stylesheet file."),
		Paragraph("PrefixCss replaces the css- prefix of an element's class, and PreferredClassName names the class outright, for CSS of your own or for tests to find the element."),

		Subheading("Cascade layers"),
		Paragraph("Each page's stylesheet starts by declaring three cascade layers, in order: gomix.reset for the reset stylesheet, gomix.tokens for the theme's semantic tokens, and gomix.recipes for the components' recipes. Utility rules come after them, outside any layer."),
		CodeListing(stylingLayersSnippet),
		Paragraph("A rule in a later layer beats a rule in an earlier one, and a rule outside every layer beats them all, whatever the selectors' specificity or the order of the rules. So a utility on a component always wins over the component's recipe: style one instance without fighting its CSS."),
		Example("A utility overrides a recipe", utilityOverRecipe),

		Subheading("A property with no utility"),
		Paragraph("CSSProperty writes any declaration as it is, for a property no utility covers yet. It is a utility like the others, so variants wrap it. Container queries are an example: the Container variants (ContainerSm, ContainerMd and so on) need an ancestor with container-type, which has no utility yet."),
		Example("Container queries with CSSProperty", containerQuery),

		Subheading("Every utility"),
		Paragraph("The utilities, grouped as Tailwind CSS groups them. Each row is one CSS property and the utilities that write it; a name ending in an argument list stands for the family's other forms (Px, Neg, Fraction, By). Utilities with a colour (BgColor, TextColor, BorderColor and the like) also come once for each colour scale: BgBlue(100), BgBlueAlpha(100), BgBlueDark(100) and BgBlueDarkAlpha(100)."),
		Note("The styles package has the Tailwind names only for now. Long names, such as PaddingInline for Px, are planned to come as aliases of the same functions."),
		utilityReference(),
		relatedLinks(
			relatedLink{"Reference: every function of the styles package", "/reference/styles"},
			relatedLink{"Elements: the markup that utilities style", "/guides/elements"},
		),
	)
}
