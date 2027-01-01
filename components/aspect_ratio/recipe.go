package aspect_ratio

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the aspect ratio's default look. Apps can extend it.
var recipe = ui.NewRecipe("aspect-ratio",
	ui.RecipeBase(ui.RootStyle(
		styles.Relative(), styles.Aspect(value.Fraction(value.Number(4), value.Number(3))),
		styles.DirectChildren(
			styles.Absolute(), styles.Inset(0), styles.WFull(), styles.HFull(),
			styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.OverflowHidden(), styles.ObjectCover(),
		),
	)),
)
