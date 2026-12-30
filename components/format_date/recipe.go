package formatdate

// keyTabular is the variant key Tabular sets.
const keyTabular VariantKey = "tabular"

// recipe is a formatted date's look: it never breaks across lines. Apps
// can extend it.
var recipe = NewRecipe("format-date",
	RecipeBase(RootStyle(WhitespaceNowrap())),
	RecipeVariant(keyTabular, "true", RootStyle(TabularNums())),
)
