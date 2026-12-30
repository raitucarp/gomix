package designsystem

func componentLooksPage() IsComponent {
	return Content(
		Headline("Component looks"),
		Lead("Every component's look is a recipe: base styles, variants, compound variants and defaults. DesignComponent changes a component's recipe inside the design system, with the same options the recipe was written with, so a design system can add variants and restyle parts without forking a component."),
		Paragraph("Harbour adds a pill variant to the button, and gives the outline card its sand edge and a soft shadow. A component's Variant method takes the new variant by name."),
		Example("Harbour's pill button and outline card", pillButton),
		DataTable(
			[]string{"Option", "Changes"},
			[]string{"RecipeVariant(KeyVariant, \"pill\", RootStyle(...))", "Adds a variant, or adds styles to one the recipe has."},
			[]string{"RecipeVariant(KeySize, \"lg\", PartStyle(\"icon\", ...))", "Styles one part of the component in a variant."},
			[]string{"RecipeBase(RootStyle(...))", "Adds to the styles every variant shares."},
			[]string{"RecipeCompound(...)", "Styles a combination of variants, such as solid and small."},
			[]string{"RecipeDefault(KeySize, \"lg\")", "Changes the variant a component has when it picks none; only with UseDesignSystem."},
		),
		Paragraph("Inside an element Harbour is applied to, its recipes are written for that element alone, so the rest of the page keeps the components' own look. With UseDesignSystem they replace the registered recipes, defaults included, for the whole app."),
		RelatedLinks(
			RelatedLink{Title: "Button", Path: "/components/button"},
			RelatedLink{Title: "Card", Path: "/components/card"},
		),
	)
}
