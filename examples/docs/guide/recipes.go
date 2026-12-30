package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   4,
		Slug:    "recipes",
		Title:   "Recipes",
		Summary: "Give a component its default look, compiled once per page.",
		Content: recipes,
	})
}

func recipes() IsComponent {
	return Content(
		Headline("Recipes"),
		Lead("A recipe is the default look of a component: base styles for each part, variants chosen by data attributes, and defaults."),
		Paragraph("A page includes the CSS of the recipes it uses once, however many times a component appears. Recipe styles sit in a cascade layer below utility styles, so a style set on one element always wins over the recipe."),
		Paragraph("The badge below is a recipe written in this guide's own file:"),
		Example("Badge variants across palettes", badges),
	)
}

// The values of the guide's badge recipe.
const (
	badgeSolid   = "solid"
	badgeSubtle  = "subtle"
	badgeOutline = "outline"
)

var badgeRecipe = NewRecipe("guide-badge",
	RecipeBase(RootStyle(
		InlineFlex(), ItemsCenter(), Px(2), Py(1),
		RoundedMd(), TextXs(), FontMedium(),
	)),
	RecipeVariant(KeyVariant, badgeSolid, RootStyle(
		BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
	)),
	RecipeVariant(KeyVariant, badgeSubtle, RootStyle(
		BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk),
	)),
	RecipeVariant(KeyVariant, badgeOutline, RootStyle(
		Border(), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk),
	)),
	RecipeDefault(KeyVariant, badgeSubtle),
)

func badges() IsComponent {
	badge := func(variant string, palette Palette) IsElement {
		element := Span(Text(variant)).Element()
		badgeRecipe.Part(element, RootPart)
		badgeRecipe.Set(element, KeyVariant, variant)
		SetPalette(element, palette)
		return element
	}
	rows := Div().Element().Style(CssFlex(), FlexCol(), Gap(3))
	for _, palette := range []Palette{PaletteBlue, PaletteGreen, PalettePink} {
		rows.Children(Div(
			badge(badgeSolid, palette),
			badge(badgeSubtle, palette),
			badge(badgeOutline, palette),
		).Element().Style(CssFlex(), Gap(2)))
	}
	return rows
}
