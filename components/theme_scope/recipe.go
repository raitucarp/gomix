package themescope

// keyTransparent is the variant key Transparent sets.
const keyTransparent VariantKey = "transparent"

// recipe paints a scope with its own background and text colour, which
// is what makes a forced scheme visible. Apps can extend it.
var recipe = NewRecipe("theme-scope",
	RecipeBase(RootStyle(BgColor(TokenSurface), TextColor(TokenInk))),
	RecipeVariant(keyTransparent, "true", RootStyle(BgTransparent())),
)
