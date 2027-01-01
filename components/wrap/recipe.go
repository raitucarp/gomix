package wrap

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the wrap's default look. Apps can extend it.
var recipe = ui.NewRecipe("wrap",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexWrap(), styles.Gap(2)),
		ui.PartStyle(partItem, styles.Flex(), styles.ItemsStart()),
	),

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
)
