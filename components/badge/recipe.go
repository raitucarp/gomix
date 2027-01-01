package badge

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the badge's default look. Apps can extend it.
var recipe = ui.NewRecipe("badge",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.RoundedSm(),
			styles.FontMedium(), styles.WhitespaceNowrap(), styles.SelectNone(),
			styles.Border(), styles.BorderTransparent(),
			styles.TabularNums(),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.BorderColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.TextColor(ui.TokenPaletteInk)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.RootStyle(styles.TextXs(), styles.Px(1), styles.MinH(4), styles.Leading(4)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.TextXs(), styles.PxBy(value.Rem(0.375)), styles.MinH(5)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.TextSm(), styles.Px(2), styles.MinH(6)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.TextSm(), styles.PxBy(value.Rem(0.625)), styles.MinH(7)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeSm)),
)
