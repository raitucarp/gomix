package stat

// groupRecipe is the look of a group of stats.
var groupRecipe = NewRecipe("stat-group",
	RecipeBase(RootStyle(Flex(), FlexWrap(), Gap(6), ItemsStart())),
)
