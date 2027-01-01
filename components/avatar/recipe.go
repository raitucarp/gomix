package avatar

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the avatar's default look. Apps can extend it.
var recipe = ui.NewRecipe("avatar",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Relative(), styles.FlexNone(),
			styles.AlignMiddle(), styles.FontMedium(), styles.SelectNone(), styles.Uppercase(),
		),
		ui.PartStyle(partFallback,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.WFull(), styles.HFull(),
			styles.Rounded(value.Literal("inherit")), styles.LeadingNone(),
			styles.DirectChildren(styles.SizeBy(value.Percent(60))),
		),
		ui.PartStyle(partImage,
			styles.Absolute(), styles.Inset(0), styles.WFull(), styles.HFull(), styles.ObjectCover(), styles.Rounded(value.Literal("inherit")),
			styles.In(styles.SelectorParam(`.gomix-avatar[data-state="error"]`), styles.Hidden()),
		),
		ui.PartStyle(partStatus,
			styles.Absolute(), styles.End(0), styles.Bottom(0), styles.SizeBy(value.Percent(30)), styles.Rounded(value.Px(9999)),
			styles.Border(value.Rem(0.125)), styles.BorderColor(ui.TokenSurface), styles.BgColor(ui.TokenInkFaint),
			styles.Data(styles.SelectorParam(`status="online"`), styles.BgColor(ui.TokenInkSuccess)),
			styles.Data(styles.SelectorParam(`status="away"`), styles.BgColor(ui.TokenInkWarning)),
			styles.Data(styles.SelectorParam(`status="busy"`), styles.BgColor(ui.TokenInkError)),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partFallback, styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partFallback, styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partFallback, styles.Border(), styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenPaletteInk)),
	),

	ui.RecipeVariant(ui.KeySize, string(Size2xs), ui.RootStyle(styles.SizeBy(value.Rem(1.5)), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.SizeBy(value.Rem(2)), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.SizeBy(value.Rem(2.25)), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.SizeBy(value.Rem(2.5)), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.SizeBy(value.Rem(2.75)), styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.SizeBy(value.Rem(3)), styles.TextLg())),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.SizeBy(value.Rem(4)), styles.TextXl())),
	ui.RecipeVariant(ui.KeySize, string(SizeFull), ui.RootStyle(styles.WFull(), styles.HAuto(), styles.Aspect(value.Ratio(value.Number(1), value.Number(1))))),

	ui.RecipeVariant(keyShape, string(ShapeFull), ui.RootStyle(styles.Rounded(value.Px(9999)))),
	ui.RecipeVariant(keyShape, string(ShapeRounded), ui.RootStyle(styles.RoundedLg())),
	ui.RecipeVariant(keyShape, string(ShapeSquare), ui.RootStyle(styles.RoundedNone())),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(keyShape, string(ShapeFull)),
)
