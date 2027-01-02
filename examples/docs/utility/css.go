package utility

func init() {
	Register(DocumentationPage{
		Section: Styles,
		Order:   4,
		Slug:    "css",
		Title:   "From utilities to CSS",
		Summary: "How utilities become one class and one rule each, the cascade layers, and properties with no utility.",
		Content: cssPage,
	})
}

func cssPage() IsComponent {
	return Content(
		Headline("From utilities to CSS"),
		Lead("Style does not write CSS: it records declarations, and the page turns them into the smallest stylesheet that covers what it uses."),
		Paragraph("Style does not write CSS. It records the element's declarations in data-style attributes, one per variant, and names a class after them: css- and eight hexadecimal digits of a hash of those declarations. Elements styled alike get the same name, whatever their content, so a page has one rule for each distinct style however often it appears."),
		Example("Elements styled alike share one class", sharedClassNames),
		Paragraph("When the page renders, it collects the classes of the elements it contains, writes one rule for each, and removes the data-style attributes. Rules for variants come after the plain rules, in a fixed order: states and other selectors, then preferences such as dark mode, then breakpoints from narrow to wide, so the widest breakpoint that applies wins. Rules for one variant share one media query. The CSS goes into the page's head, so a page carries exactly the CSS it uses and needs no stylesheet file."),
		Paragraph("PrefixCss replaces the css- prefix of an element's class, and PreferredClassName names the class outright, for CSS of your own or for tests to find the element."),
		Subheading("Cascade layers"),
		Paragraph("Each page's stylesheet starts by declaring five cascade layers, in order: gomix.paint for how the page's drawings are filled and stroked, gomix.reset for the reset stylesheet, gomix.tokens for the theme's semantic tokens, gomix.recipes for the components' recipes, and gomix.accessibility for what keeps components usable in forced-colours mode, which no recipe rule can override. Utility rules come after them, outside any layer."),
		Paragraph("The paint layer holds what drawings said in attributes. An icon's svg element arrives with its stroke, its fill and its size as attributes, the same on every icon of a set; the page moves them into one rule per set and gives each drawing that rule's class instead. The layer comes first, so any other style overrides it, as it overrode the attributes."),
		CodeListing(stylingLayersSnippet),
		Paragraph("A rule in a later layer beats a rule in an earlier one, and a rule outside every layer beats them all, whatever the selectors' specificity or the order of the rules. So a utility on a component always wins over the component's recipe: style one instance without fighting its CSS."),
		Example("A utility overrides a recipe", utilityOverRecipe),
		Subheading("A property with no utility"),
		Paragraph("CSSProperty writes any declaration as it is, for a property no utility covers yet. It is a utility like the others, so variants wrap it. Container queries are an example: the Container variants (ContainerSm, ContainerMd and so on) need an ancestor with container-type, which has no utility yet."),
		Example("Container queries with CSSProperty", containerQuery),
	)
}
