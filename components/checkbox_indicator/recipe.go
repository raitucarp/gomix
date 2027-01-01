package checkbox_indicator

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the checkbox indicator's default look. Apps can extend it.
var recipe = ui.NewRecipe("checkbox-indicator",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedSm(),
			styles.TextColor(ui.TokenPaletteOnFill), styles.TransitionColors(),
			whenIn(disabledSelectors, styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			whenIn(focusSelectors, styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partCheck, styles.Hidden(), whenParentIn(checkedSelectors, styles.Block())),
		ui.PartStyle(partIndeterminate, styles.Hidden(), whenParentIn(indeterminateSelectors, styles.Block())),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(
			styles.BorderColor(ui.TokenEdgeStrong),
			whenMarked(styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(whenMarked(styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(
			styles.BgColor(ui.TokenPaletteSurfaceTint), styles.BorderColor(ui.TokenPaletteSurfaceTint),
			whenMarked(styles.TextColor(ui.TokenPaletteInk)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.BorderTransparent(), whenMarked(styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Inverted),
		ui.RootStyle(styles.TextColor(ui.TokenPaletteInk), whenMarked(styles.BorderColor(ui.TokenPaletteFill))),
	),
	ui.RecipeVariant(keyFilled, "true", ui.RootStyle(styles.BgColor(ui.TokenSurface))),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.W(3), styles.H(3), styles.TextSizeBy(value.Rem(0.625)))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.W(3.5), styles.H(3.5), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.W(4), styles.H(4), styles.TextSizeBy(value.Rem(0.875)))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.W(5), styles.H(5), styles.TextBase())),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)

// keyFilled is the variant key Filled sets.
const keyFilled ui.VariantKey = "filled"
