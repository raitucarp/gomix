package statistic

// groupRecipe is the look of a group of statistics.
var groupRecipe = NewRecipe("statistic-group",
	RecipeBase(RootStyle(Flex(), FlexWrap(), Gap(6), ItemsStart())),
)
