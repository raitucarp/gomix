package status

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the status's default look. Apps can extend it.
var recipe = ui.NewRecipe("status",
	ui.RecipeBase(
		// The indicator's colour tells the status: forced-colours mode keeps it,
		// framed so it shows on any background.
		ui.PartStyle(partIndicator, ui.ForcedColorsKeep(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(value.SystemCanvasText))),
		ui.RootStyle(styles.InlineFlex(), styles.ItemsCenter(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partIndicator, styles.FlexNone(), styles.Rounded(value.Literal("9999px")), styles.BgColor(ui.TokenPaletteFill)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.GapBy(value.Rem(0.375)), styles.TextXs()), ui.PartStyle(partIndicator, styles.W(2), styles.H(2))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.Gap(2), styles.TextSm()), ui.PartStyle(partIndicator, styles.WBy(value.Rem(0.625)), styles.HValueBy(value.Rem(0.625)))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.Gap(2), styles.TextBase()), ui.PartStyle(partIndicator, styles.W(3), styles.H(3))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
