package em

// recipe is the emphasis's default look: italic, and a little heavier in
// the theme's foreground colour, so it stands out even in fonts whose
// italic is faint.
var recipe = NewRecipe("em",
	RecipeBase(
		RootStyle(Italic(), FontMedium(), TextColor(TokenInk)),
	),
)
