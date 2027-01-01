package mark

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the mark's default look.
var recipe = ui.NewRecipe("mark",
	ui.RecipeBase(
		ui.RootStyle(styles.RoundedXs(), styles.PxBy(value.Literal("0.125em")), styles.BoxDecorationClone()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextInherit()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(TextOnly),
		ui.RootStyle(styles.BgTransparent(), styles.TextColor(ui.TokenPaletteInk), styles.FontSemibold(), styles.Px(0)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.BgTransparent(), styles.TextInherit(), styles.Px(0)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
)
