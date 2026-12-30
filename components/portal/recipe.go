package portal

// recipe keeps a portal's root out of the layout. Apps can extend it.
var recipe = NewRecipe("portal",
	RecipeBase(RootStyle(Contents())),
)
