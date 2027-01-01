package kbd

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the key's default look: a small monospaced cap in the
// palette's colours.
var recipe = ui.NewRecipe("kbd",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
			styles.FontMono(), styles.FontMedium(), styles.WhitespacePre(), styles.RoundedSm(),
		),
		ui.PartStyle(partGroup, styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.FontSans()),
		ui.PartStyle(partSeparator, styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextXs(), styles.MinW(4), styles.H(4), styles.Px(1))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextSm(), styles.MinW(5), styles.H(5), styles.Px(1))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextBase(), styles.MinW(6), styles.H(6), styles.Px(2))),

	ui.RecipeVariant(ui.KeyVariant, string(Raised),
		ui.RootStyle(
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk),
			// Sides set one by one: the declarations are sorted by name, so a
			// border-width shorthand would undo the thicker bottom edge.
			styles.BorderX(), styles.BorderT(), styles.BorderB(value.Literal("2px")), styles.BorderColor(ui.TokenPaletteSurfaceStrong),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.Border(), styles.BorderColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.TextColor(ui.TokenPaletteInk)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Raised)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
