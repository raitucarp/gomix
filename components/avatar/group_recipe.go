package avatar

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// groupRecipe is the avatar group's default look. Apps can extend it.
var groupRecipe = ui.NewRecipe("avatar-group",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.Isolate(),
			styles.DirectChildren(styles.Border(value.Rem(0.125)), styles.BorderColor(ui.TokenSurface)),
		),
	),
	ui.RecipeVariant(ui.KeySize, string(Size2xs), ui.RootStyle(styles.Ps(1), styles.DirectChildren(styles.NegMs(1)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.PsBy(value.Rem(0.375)), styles.DirectChildren(styles.MsBy(value.Rem(-0.375))))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.Ps(2), styles.DirectChildren(styles.NegMs(2)))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.PsBy(value.Rem(0.625)), styles.DirectChildren(styles.MsBy(value.Rem(-0.625))))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.Ps(3), styles.DirectChildren(styles.NegMs(3)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.PsBy(value.Rem(0.875)), styles.DirectChildren(styles.MsBy(value.Rem(-0.875))))),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.Ps(4), styles.DirectChildren(styles.NegMs(4)))),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
