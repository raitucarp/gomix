package button

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the button's default look. Apps can extend it.
var recipe = ui.NewRecipe("button",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.Relative(),
			styles.FontFamilyBy(value.Literal("inherit")), styles.FontMedium(), styles.WhitespaceNowrap(),
			styles.SelectNone(), styles.CursorPointer(), styles.NoUnderline(),
			styles.Border(), styles.BorderSolid(), styles.BorderTransparent(), styles.BgTransparent(), styles.RoundedMd(),
			styles.TransitionColors(), styles.Duration(150),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Literal("2px"))),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			ui.StateLoading(styles.CursorProgress()),
			// An icon-only button (IconButton, CloseButton) is square,
			// whatever its size's padding.
			styles.Is(styles.SelectorParam("[data-icon-only][data-size]"), styles.Px(0), styles.AspectSquare()),
		),
		ui.PartStyle(partIcon, styles.FlexNone(), styles.WBy(value.Em(1.25)), styles.HValueBy(value.Em(1.25))),
		ui.PartStyle(partContent, styles.InlineFlex(), styles.ItemsCenter(), styles.GapBy(value.Em(0.5)), styles.Opacity(value.Number(0))),
		ui.PartStyle(partOverlay, styles.Absolute(), styles.Inset(0), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(
			styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill),
			styles.Hover(styles.BgColor(ui.TokenPaletteFillHover)), ui.StateExpanded(styles.BgColor(ui.TokenPaletteFillHover)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk),
			styles.Hover(styles.BgColor(ui.TokenPaletteSurfaceTint)), ui.StateExpanded(styles.BgColor(ui.TokenPaletteSurfaceTint)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.RootStyle(
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk), styles.BorderColor(ui.TokenPaletteSurfaceTint),
			styles.Hover(styles.BgColor(ui.TokenPaletteSurfaceTint)), ui.StateExpanded(styles.BgColor(ui.TokenPaletteSurfaceTint)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(
			styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk),
			styles.Hover(styles.BgColor(ui.TokenPaletteSurfaceSoft)), ui.StateExpanded(styles.BgColor(ui.TokenPaletteSurfaceSoft)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Ghost),
		ui.RootStyle(
			styles.BgTransparent(), styles.TextColor(ui.TokenPaletteInk),
			styles.Hover(styles.BgColor(ui.TokenPaletteSurfaceSoft)), ui.StateExpanded(styles.BgColor(ui.TokenPaletteSurfaceSoft)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.TextColor(ui.TokenPaletteInk), styles.Hover(styles.Underline())),
	),

	ui.RecipeVariant(ui.KeySize, string(Size2xs), ui.RootStyle(styles.H(6), styles.MinW(6), styles.Px(2), styles.Gap(1), styles.TextXs(), styles.RoundedSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.H(8), styles.MinW(8), styles.Px(3), styles.Gap(1), styles.TextXs(), styles.RoundedSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.H(9), styles.MinW(9), styles.Px(3), styles.Gap(2), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.H(10), styles.MinW(10), styles.Px(4), styles.Gap(2), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.H(11), styles.MinW(11), styles.Px(5), styles.Gap(3), styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.H(12), styles.MinW(12), styles.Px(5), styles.Gap(3), styles.TextBase(), styles.RoundedLg())),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.H(16), styles.MinW(16), styles.Px(7), styles.Gap(3), styles.TextLg(), styles.RoundedLg())),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
