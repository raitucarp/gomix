package flex

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the flex's default look. Apps can extend it.
var recipe = ui.NewRecipe("flex",
	ui.RecipeBase(ui.RootStyle(styles.Flex())),

	ui.RecipeVariant(keyDirection, string(DirectionRow), ui.RootStyle(styles.FlexRow())),
	ui.RecipeVariant(keyDirection, string(DirectionColumn), ui.RootStyle(styles.FlexCol())),
	ui.RecipeVariant(keyDirection, string(DirectionRowReverse), ui.RootStyle(styles.FlexRowReverse())),
	ui.RecipeVariant(keyDirection, string(DirectionColumnReverse), ui.RootStyle(styles.FlexColReverse())),

	ui.RecipeVariant(keyAlign, string(AlignStart), ui.RootStyle(styles.ItemsStart())),
	ui.RecipeVariant(keyAlign, string(AlignCenter), ui.RootStyle(styles.ItemsCenter())),
	ui.RecipeVariant(keyAlign, string(AlignEnd), ui.RootStyle(styles.ItemsEnd())),
	ui.RecipeVariant(keyAlign, string(AlignStretch), ui.RootStyle(styles.ItemsStretch())),
	ui.RecipeVariant(keyAlign, string(AlignBaseline), ui.RootStyle(styles.ItemsBaseline())),

	ui.RecipeVariant(keyJustify, string(Start), ui.RootStyle(styles.JustifyStart())),
	ui.RecipeVariant(keyJustify, string(Center), ui.RootStyle(styles.JustifyCenter())),
	ui.RecipeVariant(keyJustify, string(End), ui.RootStyle(styles.JustifyEnd())),
	ui.RecipeVariant(keyJustify, string(Between), ui.RootStyle(styles.JustifyBetween())),
	ui.RecipeVariant(keyJustify, string(Around), ui.RootStyle(styles.JustifyAround())),
	ui.RecipeVariant(keyJustify, string(Evenly), ui.RootStyle(styles.JustifyEvenly())),

	ui.RecipeVariant(keyWrap, "wrap", ui.RootStyle(styles.FlexWrap())),
	ui.RecipeVariant(keyWrap, "wrap-reverse", ui.RootStyle(styles.FlexWrapReverse())),

	ui.RecipeVariant(keyInline, "true", ui.RootStyle(styles.InlineFlex())),
)
