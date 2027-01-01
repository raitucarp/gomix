package em

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the emphasis's default look: italic, and a little heavier in
// the theme's foreground colour, so it stands out even in fonts whose
// italic is faint.
var recipe = ui.NewRecipe("em",
	ui.RecipeBase(
		ui.RootStyle(styles.Italic(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
	),
)
