package statistic

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// groupRecipe is the look of a group of statistics.
var groupRecipe = ui.NewRecipe("statistic-group",
	ui.RecipeBase(ui.RootStyle(styles.Flex(), styles.FlexWrap(), styles.Gap(6), styles.ItemsStart())),
)
