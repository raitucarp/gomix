package chat

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// composerRecipe is the composer's default look. Apps can extend it.
var composerRecipe = ui.NewRecipe("chat-composer",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.ItemsEnd(), styles.Gap(2), styles.FlexNone(), styles.Px(4), styles.Py(3), styles.BorderT(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partActions, styles.Flex(), styles.ItemsCenter(), styles.Gap(1)),
		ui.PartStyle(partInput, styles.Grow(), styles.MinW(0)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm)),
	ui.RecipeVariant(ui.KeySize, string(SizeMd)),
	ui.RecipeVariant(ui.KeySize, string(SizeLg)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),

	ui.RecipeStylesheet(composerStylesheet),
)
