package spinner

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the spinner's default look. Apps can extend it.
var recipe = ui.NewRecipe("spinner",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineBlock(), styles.FlexNone(), styles.Rounded(value.Literal("9999px")), styles.AnimateSpin(),
			// Per-axis colours rather than the border-color shorthand, which
			// would be written after, and override, the transparent sides.
			styles.Border(value.Rem(0.125)), styles.BorderSolid(), styles.BorderXCurrent(), styles.BorderYCurrent(),
			styles.BorderBottomTransparent(), styles.BorderStartTransparent(),
			styles.Data(styles.SelectorParam("palette"), styles.TextColor(ui.TokenPaletteInk)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeInherit), ui.RootStyle(styles.SizeBy(value.Em(1)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.W(3), styles.H(3))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.W(4), styles.H(4))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.W(5), styles.H(5))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.W(8), styles.H(8), styles.Border(value.Rem(0.1875)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.W(10), styles.H(10), styles.Border(value.Rem(0.1875)))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
