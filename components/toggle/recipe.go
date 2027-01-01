package toggle

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the toggle's default look. Apps can extend it.
var recipe = ui.NewRecipe("toggle",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
			styles.FontFamilyBy(value.Literal("inherit")), styles.FontMedium(), styles.WhitespaceNowrap(), styles.SelectNone(), styles.CursorPointer(),
			styles.Border(), styles.BorderSolid(), styles.BorderTransparent(), styles.RoundedMd(),
			styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.TransitionColors(), styles.Duration(150),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Literal("2px"))),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partIcon, styles.FlexNone(), styles.WBy(value.Em(1.25)), styles.HValueBy(value.Em(1.25))),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Ghost),
		ui.RootStyle(ui.StatePressed(styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(
			styles.BorderColor(ui.TokenEdge),
			ui.StatePressed(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(
			styles.BgColor(ui.TokenSurfaceTint), styles.Hover(styles.BgColor(ui.TokenSurfaceStrong)),
			ui.StatePressed(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.H(8), styles.MinW(8), styles.Px(2), styles.Gap(1), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.H(9), styles.MinW(9), styles.Px(2), styles.Gap(2), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.H(10), styles.MinW(10), styles.Px(3), styles.Gap(2), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.H(11), styles.MinW(11), styles.Px(4), styles.Gap(2), styles.TextBase())),

	ui.RecipeDefault(ui.KeyVariant, string(Ghost)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
