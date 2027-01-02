package radio_indicator

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the radio indicator's default look. Apps can extend it. Circles
// use a 50% radius: RoundedFull writes calc(infinity+1px), which is not
// valid CSS.
var recipe = ui.NewRecipe("radio-indicator",
	ui.RecipeBase(
		// The dot is painted in the text colour, which forced-colours mode
		// would turn into the background: keep it in the system's text colour.
		ui.PartStyle(partDot, ui.ForcedColorsKeep(styles.BgColor(value.SystemCanvasText))),
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.Rounded(value.Percent(50)),
			styles.TextColor(ui.TokenPaletteOnFill), styles.TransitionColors(),
			whenIn(disabledSelectors, styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			whenIn(focusSelectors, styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partDot,
			styles.Hidden(), styles.WFraction(0.4), styles.HFraction(0.4), styles.Rounded(value.Percent(50)), styles.BgCurrent(),
			whenParentChecked(styles.Block()),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(
			styles.BorderColor(ui.TokenEdgeStrong),
			whenChecked(styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(
			styles.BgColor(ui.TokenPaletteSurfaceTint), styles.BorderColor(ui.TokenPaletteSurfaceTint),
			whenChecked(styles.TextColor(ui.TokenPaletteInk)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(whenChecked(styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteInk))),
		ui.PartStyle(partDot, styles.WFraction(0.6), styles.HFraction(0.6)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Inverted),
		ui.RootStyle(styles.BgColor(ui.TokenSurface), whenChecked(styles.BorderColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteFill))),
	),
	ui.RecipeVariant(keyFilled, "true", ui.RootStyle(styles.BgColor(ui.TokenSurface))),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.W(3), styles.H(3))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.W(3.5), styles.H(3.5))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.W(4), styles.H(4))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.W(5), styles.H(5))),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)

// keyFilled is the variant key Filled sets.
const keyFilled ui.VariantKey = "filled"
