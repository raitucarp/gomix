package code

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// preformatted undoes the chip inside a pre element, where the code is a
// block that its container draws. Each variant applies it, so it wins over
// the variant's own colours.
var preformatted = styles.In(styles.SelectorParam("pre"),
	styles.BgTransparent(), styles.TextInherit(), styles.Border(value.Literal("0")), styles.P(0), styles.RoundedNone(),
	styles.TextSizeBy(value.Literal("inherit")), styles.LeadingBy(value.Literal("inherit")),
)

// recipe is the code chip's default look. Sizes come before variants so
// that preformatted, applied by each variant, also undoes their padding.
var recipe = ui.NewRecipe("code",
	ui.RecipeBase(
		ui.RootStyle(styles.FontMono(), styles.RoundedSm(), styles.BoxDecorationClone(), styles.WrapBreakWord()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.TextXs(), styles.Px(1))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextSm(), styles.Px(1), styles.PyBy(value.Literal("0.0625rem")))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextBase(), styles.Px(2), styles.PyBy(value.Literal("0.125rem")))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextLg(), styles.Px(2), styles.PyBy(value.Literal("0.125rem")))),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill), preformatted),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk), preformatted),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk), preformatted),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.Border(), styles.BorderColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk), preformatted),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.TextColor(ui.TokenPaletteInk), preformatted),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeSm)),
)
