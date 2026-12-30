package form

// recipe stacks a form's fields with room between them. Apps can extend it.
var recipe = NewRecipe("form",
	RecipeBase(
		RootStyle(Grid(), Gap(6), MinW(0)),
	),
)
