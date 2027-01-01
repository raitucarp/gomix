package highlight

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the look of the matches; the text around them is left as it
// is.
var recipe = ui.NewRecipe("highlight",
	ui.RecipeBase(
		ui.PartStyle(partMatch, styles.RoundedXs(), styles.PxBy(value.Literal("0.125em")), styles.BoxDecorationClone()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partMatch, styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextInherit()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partMatch, styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(TextOnly),
		ui.PartStyle(partMatch, styles.BgTransparent(), styles.TextColor(ui.TokenPaletteInk), styles.FontSemibold(), styles.Px(0)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.PartStyle(partMatch, styles.BgTransparent(), styles.TextInherit(), styles.Px(0)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
)
