package container

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the container's default look. Apps can extend it.
var recipe = ui.NewRecipe("container",
	ui.RecipeBase(ui.RootStyle(styles.WFull(), styles.MxAuto(), styles.Px(4), styles.Md(styles.Px(6)), styles.Lg(styles.Px(8)))),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.MaxW3xl())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.MaxW5xl())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.MaxW7xl())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.MaxWBy(value.Rem(90)))),

	ui.RecipeVariant(keyFluid, "true", ui.RootStyle(styles.MaxWNone())),
	ui.RecipeVariant(keyCenterContent, "true", ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.ItemsCenter())),

	ui.RecipeDefault(ui.KeySize, string(SizeXl)),
)
