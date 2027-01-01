package simple_grid

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the simple grid's default look. Apps can extend it.
var recipe = ui.NewRecipe("simple-grid",
	ui.RecipeBase(ui.RootStyle(styles.Grid(), styles.DirectChildren(styles.MinW(0)))),
)
