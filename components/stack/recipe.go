package stack

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the stack's default look. Apps can extend it.
var recipe = ui.NewRecipe("stack",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.Gap(2)),
		ui.PartStyle(partSeparator,
			styles.M(0), styles.Border(value.Number(0)), styles.BorderSolid(), styles.BorderColor(ui.TokenEdge), styles.SelfStretch(),
		),
	),

	ui.RecipeVariant(keyDirection, string(DirectionColumn),
		ui.RootStyle(styles.FlexCol()),
		ui.PartStyle(partSeparator, styles.BorderT()),
	),
	ui.RecipeVariant(keyDirection, string(DirectionRow),
		ui.RootStyle(styles.FlexRow()),
		ui.PartStyle(partSeparator, styles.BorderS()),
	),
	ui.RecipeVariant(keyDirection, string(DirectionColumnReverse),
		ui.RootStyle(styles.FlexColReverse()),
		ui.PartStyle(partSeparator, styles.BorderT()),
	),
	ui.RecipeVariant(keyDirection, string(DirectionRowReverse),
		ui.RootStyle(styles.FlexRowReverse()),
		ui.PartStyle(partSeparator, styles.BorderS()),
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

	ui.RecipeDefault(keyDirection, string(DirectionColumn)),
)
