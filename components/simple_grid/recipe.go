package simple_grid

// recipe is the simple grid's default look. Apps can extend it.
var recipe = NewRecipe("simple-grid",
	RecipeBase(RootStyle(Grid(), DirectChildren(MinW(0)))),
)
