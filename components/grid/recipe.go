package grid

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the grid's default look. Apps can extend it.
var recipe = ui.NewRecipe("grid",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid()),
		ui.PartStyle(partItem, styles.MinW(0)),
	),

	ui.RecipeVariant(keyAutoFlow, string(AutoFlowRow), ui.RootStyle(styles.GridFlowRow())),
	ui.RecipeVariant(keyAutoFlow, string(AutoFlowColumn), ui.RootStyle(styles.GridFlowCol())),
	ui.RecipeVariant(keyAutoFlow, string(AutoFlowDense), ui.RootStyle(styles.GridFlowDense())),
	ui.RecipeVariant(keyAutoFlow, string(AutoFlowRowDense), ui.RootStyle(styles.GridFlowRowDense())),
	ui.RecipeVariant(keyAutoFlow, string(AutoFlowColumnDense), ui.RootStyle(styles.GridFlowColDense())),

	ui.RecipeVariant(keyAlign, string(AlignStart), ui.RootStyle(styles.ItemsStart())),
	ui.RecipeVariant(keyAlign, string(AlignCenter), ui.RootStyle(styles.ItemsCenter())),
	ui.RecipeVariant(keyAlign, string(AlignEnd), ui.RootStyle(styles.ItemsEnd())),
	ui.RecipeVariant(keyAlign, string(AlignStretch), ui.RootStyle(styles.ItemsStretch())),
	ui.RecipeVariant(keyAlign, string(AlignBaseline), ui.RootStyle(styles.ItemsBaseline())),

	ui.RecipeVariant(keyInline, "true", ui.RootStyle(styles.InlineGrid())),
)
