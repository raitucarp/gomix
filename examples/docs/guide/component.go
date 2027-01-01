package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   8,
		Slug:    "your-own-component",
		Title:   "Writing your own component",
		Summary: "Build a component with a recipe, variants, sizes and a palette, the way gomix's own are built.",
		Content: ownComponent,
	})
}

func ownComponent() IsComponent {
	return Content(
		Headline("Writing your own component"),
		Lead("A gomix component is a constructor that builds elements, a recipe that styles them, and options that choose among the recipe's variants. This guide builds a callout that way, and the callout on this page is the code shown."),
		Example("The finished callout", calloutDefault),

		Subheading("The shape of a component package"),
		Paragraph("gomix's own components each live in a package of their own, and the accordion is a good one to read. One purpose per file:"),
		DataTable([]string{"File", "What it holds"},
			[]string{"doc.go", "The package comment, with a usage example, and the go:generate line of gomix shortcuts."},
			[]string{"variant.go, size.go", "The option types: named string types and their values."},
			[]string{"parts.go", "The names of the component's parts."},
			[]string{"recipe.go", "The recipe: every style the component has."},
			[]string{"root.go, item.go, ...", "One constructor per part, with its options."},
			[]string{"shortcuts.go", "Written by gomix shortcuts."},
			[]string{"accordion_test.go", "Markup, behaviour and CSS tests."},
		),
		Paragraph("In a package of its own, the constructor is called Root, so aliasing flattens it: accordion.Root is Accordion in an app, accordion.Item is AccordionItem. The callout here lives in this site's guide package instead, so its names carry Callout themselves."),
		Paragraph("A component package names what it uses with its package, as in element.Div, styles.P and ui.PaletteBlue, and has no alias.go: aliases belong to an app's packages, and in a library they would join its exported API."),

		Subheading("Option types"),
		Paragraph("Every option takes a named type, never a bare string, so only its values compile and gomix shortcuts can find them. Sizes use the short names of the rest of gomix and add long names, which get shortcuts too."),
		CodeListing(SourceFile(guideQuotedSources, "callout_variant.go")),
		CodeListing(SourceFile(guideQuotedSources, "callout_size.go")),

		Subheading("Parts"),
		Paragraph("A part is an element of the component that the recipe styles: the root, and here an icon, a title and a body. Marking an element as a part gives it the class gomix-guide-callout__title, a data-scope naming the component and a data-part naming the part, so the recipe and the reader's own CSS can find it."),
		CodeListing(SourceFile(guideQuotedSources, "callout_parts.go")),

		Subheading("The recipe"),
		Paragraph("The recipe holds every style of the component, so the component code only builds elements. RecipeBase styles each part; RecipeVariant adds styles when the root has a given variant or size; RecipeDefault chooses what an unset option means. The recipe's CSS is written once per page that uses it, in a cascade layer below the utilities, so a utility style on one callout still overrides it."),
		CodeListing(SourceExcerpt(guideQuotedSources, "callout_recipe.go", "calloutRecipe")),
		Paragraph("Colours are semantic tokens (TokenInk, TokenInkSoft) and palette tokens (TokenPaletteSurfaceSoft, TokenPaletteInk) only, never colour values. Semantic tokens switch in dark mode by themselves; palette tokens follow whichever palette the element or an ancestor selected. One recipe therefore covers every palette, in both colour schemes. Spacing, radii and type sizes come from the theme, so a theme change restyles the component too."),

		Subheading("The constructor and its options"),
		Paragraph("The constructor builds the elements, marks each part, and returns a component value that holds the root. Options set something and return the receiver, so they chain, and gomix shortcuts recognises them by exactly that shape. Element and Component let the callout go wherever an element goes and take utility styles."),
		CodeListing(SourceFile(guideQuotedSources, "callout.go")),

		Subheading("Variants, sizes and palettes"),
		Paragraph("Variant and Size set data-variant and data-size on the root through the recipe, and the matching variant rules apply. Palette selects a palette for the root and everything inside it."),
		Example("Variants", calloutVariants),
		Example("Sizes", calloutSizes),
		Example("Palettes", calloutPalettes),

		Subheading("Shortcuts"),
		Paragraph("In a package of its own, the component adds the shortcuts line to doc.go, and VariantSolid(), SizeLarge() and PaletteGreen() are generated from the options and types above. Here the options are written plainly, because the guide package holds many unrelated pages and their types; generating shortcuts for all of them would add methods no page needs."),
		CodeListing(aliasesShortcutsLineSnippet),
		ExternalLink("How gomix shortcuts finds options", "/guides/aliases-and-shortcuts"),

		Subheading("Accessibility and behaviour"),
		Paragraph("Prefer the platform. The accordion's items are native details elements, so opening, closing, keyboard toggling and screen-reader announcements work with no script, and a shared name keeps one item open. Reach for a script only for what HTML cannot do, such as arrow keys moving between the accordion's headings, and then share it, like the accordion's roving focus."),
		Bullets(
			"Give the root the element or role that says what the component is: the callout is a note.",
			"Hide decoration from assistive technology: the callout's icon has aria-hidden.",
			"Show state with attributes the recipe can select on (data-state, data-disabled, aria-expanded), not with classes added by hand.",
			"Keep focus visible: style focus with a palette's focus ring, never remove the outline.",
		),

		Subheading("Tests"),
		Paragraph("Test what a reader of the markup relies on: roles and attributes, that options and shortcuts set the same attributes, and that the recipe's CSS parses and has no empty declarations. Recipe.CSS compiles the recipe without a page."),
		CodeListing(SourceFile(guideQuotedSources, "callout_test.go")),
	)
}

func calloutDefault() IsComponent {
	return Callout("Saved as a draft",
		Text("Nobody else can see this page until you publish it."),
	)
}

func calloutVariants() IsComponent {
	return Div(
		Callout("Subtle", Text("Tinted with the palette.")).Variant(CalloutSubtle),
		Callout("Outline", Text("A border in the palette.")).Variant(CalloutOutline),
		Callout("Solid", Text("Filled with the palette's solid colour.")).Variant(CalloutSolid),
	).Element().Style(CssFlex(), FlexCol(), Gap(3))
}

func calloutSizes() IsComponent {
	return Div(
		Callout("Small", Text("For dense layouts.")).Size(CalloutSizeSmall),
		Callout("Medium", Text("The default.")).Size(CalloutSizeMedium),
		Callout("Large", Text("For a page's main message.")).Size(CalloutSizeLarge),
	).Element().Style(CssFlex(), FlexCol(), Gap(3))
}

func calloutPalettes() IsComponent {
	return Div(
		Callout("Information", Text("The update installs tonight.")).Palette(PaletteBlue),
		Callout("Done", Text("Your payment went through.")).Palette(PaletteGreen),
		Callout("Careful", Text("This cannot be undone.")).Palette(PaletteRed).Variant(CalloutSolid),
	).Element().Style(CssFlex(), FlexCol(), Gap(3))
}
